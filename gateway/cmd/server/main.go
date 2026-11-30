package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"shopmate-gateway/internal/auth"
	"shopmate-gateway/internal/config"
	"shopmate-gateway/internal/feedback"
	"shopmate-gateway/internal/order"
	"shopmate-gateway/internal/proxy"
	"shopmate-gateway/internal/trace"
)

func main() {
	cfg := config.Load()

	gdb, err := gorm.Open(mysql.Open(cfg.MySQLDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("连接 MySQL 失败: %v", err)
	}

	rp, err := proxy.New(cfg.PythonUpstream)
	if err != nil {
		log.Fatalf("Python 上游地址非法: %v", err)
	}

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	ah := auth.New(gdb, cfg)
	r.Use(ah.OptionalAuth())

	// ===== Go 自己处理的基础接口 =====
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "gateway": "shopmate-go"})
	})
	r.POST("/users/register", ah.Register)
	r.POST("/users/login", ah.Login)

	r.Static("/static", cfg.StaticDir)
	r.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/static/index.html")
	})

	authed := r.Group("/")
	authed.Use(auth.RequireUser())
	authed.GET("/users/me", ah.Me)

	oh := order.New(gdb)
	authed.GET("/orders", oh.List)
	authed.GET("/orders/:id", oh.Get)

	fh := feedback.New(gdb)
	authed.POST("/feedback", fh.Create)

	// trace 公开（和 Python 一致）；用同一个参数路由兼容 /trace/recent
	th := trace.New(gdb)
	r.GET("/trace/:id", th.Get)

	// ===== 其余全部转发给 Python（/chat /rag /ops /feedback /trace /docs ...）=====
	r.NoRoute(proxy.Handler(rp))

	log.Printf("shopmate-go gateway listening on :%s -> python %s", cfg.AppPort, cfg.PythonUpstream)
	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("启动失败: %v", err)
	}
}
