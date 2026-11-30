package proxy

import (
	"fmt"
	"net/http/httputil"
	"net/url"

	"github.com/gin-gonic/gin"
)

func New(target string) (*httputil.ReverseProxy, error) {
	u, err := url.Parse(target)
	if err != nil {
		return nil, err
	}
	p := httputil.NewSingleHostReverseProxy(u)
	// SSE 必须关掉缓冲，否则聊天不会逐字
	p.FlushInterval = -1
	return p, nil
}

// Handler 转发前把已验签的用户 id 放进 X-User-Id，供 Python 内部信任。
func Handler(p *httputil.ReverseProxy) gin.HandlerFunc {
	return func(c *gin.Context) {
		if uid, ok := c.Get("user_id"); ok {
			c.Request.Header.Set("X-User-Id", fmt.Sprint(uid))
		}
		p.ServeHTTP(c.Writer, c.Request)
	}
}
