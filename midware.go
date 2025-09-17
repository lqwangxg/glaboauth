package main

import (
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// 1. Request ID Middleware
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.Request.Header.Get("X-Request-Id")
		if requestID == "" {
			requestID = uuid.New().String()
		}
		c.Set("RequestID", requestID)
		c.Writer.Header().Set("X-Request-Id", requestID)
		c.Next()
	}
}

// 2. Auth check
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		// 0. 如果是回调请求，不拦截
		if path == config.CallbackUrl {
			c.Next()
			return
		}
		if validateIDTokenFromCookie(c) {
			idToken, _ := c.Cookie("gateway_id_token")
			c.Set("jwt", idToken)
			c.Next()
			return
		}

		// 1. 优先从 OAuth2-Proxy Header 获取
		user := c.GetHeader("X-User")
		if user != "" {
			c.Set("X-User", user)
		}
		email := c.GetHeader("X-Email")
		if email != "" {
			c.Set("X-Email", email)
		}
		if user != "" || email != "" {
			c.Next()
			return
		}

		// 2. 如果没有 Header，再看 Authorization
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			if strings.HasPrefix(c.Request.URL.Path, "/api/") {
				// API → 返回 401. API不跳转到OAuth认证，必须携带认证过的token.
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			} else {
				// clear cookie and redirect to authorizie page
				clearCookie(c)
				redirectToOAuth(c)
			}
			return
		}

		// 携带认证Token,去头取token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		// 3. 验证 JWT (id_token)
		claims, err := validateIDToken(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":  err.Error(),
				"status": http.StatusUnauthorized,
			})
			return
		}

		// req.Header.Add("Authorization", "Bearer "+param.AccessToken)
		// c.SetCookie()
		// 4. 存储用户信息
		c.Set("X-User", claims["sub"])
		if email, ok := claims["email"].(string); ok {
			c.Set("X-Email", email)
		}
		c.Next()
	}
}

// 3. Metrics Middleware
func MetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		duration := time.Since(start)

		status := c.Writer.Status()
		path := c.FullPath()

		log.Printf("[Metrics] %s %s %d %v",
			c.Request.Method, path, status, duration)
	}
}
