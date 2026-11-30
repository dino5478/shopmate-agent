package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort        string // Go 网关对外端口
	PythonUpstream string // Python 服务地址
	StaticDir      string // 静态页面目录

	MySQLDSN string

	JWTSecret    string
	JWTExpireMin int
}

func Load() Config {
	// 先读 gateway 自己的 .env，再读仓库根目录的 .env（先读到的优先）
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")

	cfg := Config{
		AppPort:        getenv("GATEWAY_PORT", "8000"),
		PythonUpstream: getenv("PYTHON_UPSTREAM", "http://127.0.0.1:8001"),
		StaticDir:      getenv("STATIC_DIR", "../static"),
		JWTSecret:      getenv("SECRET_KEY", "please-change-me"),
		JWTExpireMin:   getenvInt("ACCESS_TOKEN_EXPIRE_MINUTES", 30),
	}

	if dsn := os.Getenv("MYSQL_DSN"); dsn != "" {
		cfg.MySQLDSN = dsn
	} else {
		cfg.MySQLDSN = mustConvertDSN(getenv("DATABASE_URL",
			"mysql+pymysql://shopmate:shopmate_pass@127.0.0.1:3308/shopmate_dev?charset=utf8mb4"))
	}
	return cfg
}

// mysql+pymysql://user:pass@host:port/db?charset=utf8mb4
// -> user:pass@tcp(host:port)/db?charset=utf8mb4&parseTime=True&loc=Local
func mustConvertDSN(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	user, pass := "", ""
	if u.User != nil {
		user = u.User.Username()
		pass, _ = u.User.Password()
	}
	query := u.RawQuery
	if query != "" {
		query += "&"
	}
	query += "parseTime=True&loc=Local"
	return fmt.Sprintf("%s:%s@tcp(%s)%s?%s", user, pass, u.Host, u.Path, query)
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
