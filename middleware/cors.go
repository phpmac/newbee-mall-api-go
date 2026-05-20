package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/web3-mall/mall-server/global"
	"net/http"
	"strings"
)

// 处理跨域请求, 基于白名单模式
func Cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		origin := c.Request.Header.Get("Origin")

		// 白名单检查
		allowed := false
		for _, allowOrigin := range global.GVA_CONFIG.Cors.AllowOrigins {
			if origin == allowOrigin {
				allowed = true
				break
			}
		}

		if allowed {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
		}
		c.Header("Access-Control-Allow-Headers", "Content-Type,AccessToken,X-CSRF-Token, Authorization, Token,X-Token,X-User-Id,X-Requested-With")
		c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS,DELETE,PUT")
		c.Header("Access-Control-Expose-Headers", "Content-Length, Access-Control-Allow-Origin, Access-Control-Allow-Headers, Content-Type")

		// 放行所有OPTIONS方法
		if method == "OPTIONS" {
			// 非白名单Origin直接拒绝跨域预检
			if !allowed && origin != "" {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		// 非白名单Origin且非空(跨域请求), 不允许
		if !allowed && origin != "" && !isSameOrigin(c, origin) {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}

		c.Next()
	}
}

// 判断是否同源请求
func isSameOrigin(c *gin.Context, origin string) bool {
	host := c.Request.Host
	return strings.HasPrefix(origin, "http://"+host) || strings.HasPrefix(origin, "https://"+host)
}
