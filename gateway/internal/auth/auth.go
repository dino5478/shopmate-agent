package auth

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"shopmate-gateway/internal/config"
	"shopmate-gateway/internal/models"
)

type Handler struct {
	db  *gorm.DB
	cfg config.Config
}

func New(db *gorm.DB, cfg config.Config) *Handler {
	return &Handler{db: db, cfg: cfg}
}

type credReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// bindCreds 同时兼容表单（前端登录页用的是表单）和 JSON。
func bindCreds(c *gin.Context) (string, string, bool) {
	if strings.Contains(c.ContentType(), "form") {
		return c.PostForm("username"), c.PostForm("password"), true
	}
	var req credReq
	if err := c.ShouldBindJSON(&req); err != nil {
		return "", "", false
	}
	return req.Username, req.Password, true
}

func (h *Handler) Register(c *gin.Context) {
	username, password, ok := bindCreds(c)
	if !ok || len(username) < 3 || len(password) < 6 {
		c.JSON(http.StatusBadRequest, gin.H{"code": "bad_request", "message": "用户名或密码格式不正确"})
		return
	}

	var existing models.User
	err := h.db.Where("username = ?", username).First(&existing).Error
	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"code": "conflict", "message": "用户名已存在"})
		return
	}
	if err != gorm.ErrRecordNotFound {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "db_error", "message": err.Error()})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "hash_error", "message": err.Error()})
		return
	}
	u := models.User{Username: username, PasswordHash: string(hash)}
	if err := h.db.Create(&u).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "db_error", "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": u.ID, "username": u.Username})
}

func (h *Handler) Login(c *gin.Context) {
	username, password, ok := bindCreds(c)
	if !ok || username == "" || password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": "bad_request", "message": "缺少用户名或密码"})
		return
	}

	var u models.User
	if err := h.db.Where("username = ?", username).First(&u).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": "unauthorized", "message": "用户名或密码错误"})
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": "unauthorized", "message": "用户名或密码错误"})
		return
	}

	token, err := h.sign(u.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "token_error", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"access_token": token, "token_type": "bearer"})
}

func (h *Handler) sign(userID int64) (string, error) {
	claims := jwt.MapClaims{
		"sub": strconv.FormatInt(userID, 10),
		"exp": time.Now().Add(time.Duration(h.cfg.JWTExpireMin) * time.Minute).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(h.cfg.JWTSecret))
}

// OptionalAuth：有 token 就解析出 user_id 放进上下文；没有/无效也不拦。
// 这样转发给 Python 时可以带上 X-User-Id，而本地受保护路由再用 RequireUser 拦。
func (h *Handler) OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.GetHeader("Authorization")
		if strings.HasPrefix(raw, "Bearer ") {
			tokenStr := strings.TrimPrefix(raw, "Bearer ")
			if tok, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
				return []byte(h.cfg.JWTSecret), nil
			}); err == nil && tok.Valid {
				if claims, ok := tok.Claims.(jwt.MapClaims); ok {
					if sub, ok := claims["sub"].(string); ok {
						if id, err := strconv.ParseInt(sub, 10, 64); err == nil {
							c.Set("user_id", id)
						}
					}
				}
			}
		}
		c.Next()
	}
}

func RequireUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := c.Get("user_id"); !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized,
				gin.H{"code": "unauthorized", "message": "未认证或 token 无效"})
			return
		}
		c.Next()
	}
}

func (h *Handler) Me(c *gin.Context) {
	id := c.GetInt64("user_id")
	var u models.User
	if err := h.db.First(&u, id).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": "unauthorized", "message": "用户不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": u.ID, "username": u.Username})
}
