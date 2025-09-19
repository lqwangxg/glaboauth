package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/joho/godotenv"
)

var config = Config{}
var AUrl = AuthUrl{}

// main initializes the application, loads configuration, sets up the Gin router,
// configures CORS, defines routes, and starts the HTTP server.
func main() {

	// Load environment variables from .env file.
	godotenv.Load()
	// Parse environment variables into the global config struct.
	if err := env.Parse(&config); err != nil {
		fmt.Printf("%+v", err)
	}

	AUrl.AuthorizeUrl = config.AuthHost + config.AuthorizeUrl
	AUrl.AuthTokenUrl = config.AuthHost + config.AuthTokenUrl
	AUrl.AuthApiUrl = config.AuthHost + config.AuthApiUrl
	AUrl.AuthKeysUrl = config.AuthHost + config.AuthKeysUrl
	AUrl.CallbackUrl = config.BaseUrl + config.CallbackUrl
	AUrl.UserInfoUrl = config.AuthHost + config.UserInfoURL

	// Create a new Gin router.
	r := gin.Default()
	// === Middleware 套餐顺序 ===
	r.Use(gin.Recovery())        // 1. Panic 安全保护
	r.Use(gin.Logger())          // 2. 日志
	r.Use(RequestIDMiddleware()) // 3. RequestID
	// 4. CORS
	var allowOrigins []string
	if config.CorsDomains == "*" {
		allowOrigins = []string{"*"}
	} else {
		allowOrigins = strings.Split(config.CorsDomains, ",")
	}

	r.Use(cors.New(cors.Config{
		AllowOrigins:     allowOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Authorization", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length", "X-Request-Id"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	r.Use(MetricsMiddleware()) // 5. Metrics
	r.Use(AuthMiddleware())    // 6. 鉴权（如果某些路由要跳过，内部判断白名单即可）

	// Load HTML templates from the "templates" directory.
	r.LoadHTMLGlob("templates/*.html")
	// Serve favicon.ico from a static file.
	r.StaticFile("/favicon.ico", "templates/logo.png")

	// Define routes for OAuth callback, logout, and general requests.
	r.GET("/oauth/callback", onCallBack)
	r.GET("/logout", onLogout)
	r.GET("/error", func(c *gin.Context) {
		reqID, _ := c.Get("RequestID")
		error, _ := c.Get("error")
		c.HTML(http.StatusOK, "error.html", gin.H{
			"requestId": reqID,
			"title":     "Error Page",
			"Error":     error,
		})
	})
	// access service.html
	r.GET("/", func(c *gin.Context) {
		reqID, _ := c.Get("RequestID")
		jwt, _ := c.Get("jwt")
		c.HTML(http.StatusOK, "service.html", gin.H{
			"requestId": reqID,
			"title":     "Service Page",
			"status":    http.StatusOK,
			"jwt":       jwt,
		})
	})

	r.GET("/api/data", func(c *gin.Context) {
		reqID, _ := c.Get("RequestID")
		jwt, _ := c.Get("jwt")
		c.JSON(http.StatusOK, gin.H{
			"requestId": reqID,
			"title":     "Service Page",
			"jwt":       jwt,
		})
	})

	//default empty path return 404
	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found path"})
	})

	// Start the HTTP server and listen on the configured port.
	r.Run(":" + config.Port)
}

func onCallBack(c *gin.Context) {
	//callback from gitlab oauth/authorize
	auth_code := c.Query("code")
	origin_state := c.Query("state")

	if auth_code == "" || origin_state == "" {
		respondError(c, "not found auth code from OAuth Provider, or origin state missed.")
		return
	}

	// 验证state
	payload, err := validateState(origin_state, "web")
	if err != nil {
		respondError(c, "state validation failed."+err.Error())
		return
	}

	// Exchange the authorization code for an access token.
	tokenResp, err := exchangeCodeForToken(auth_code, origin_state)
	if err != nil {
		respondError(c, "exchange code for token failed."+err.Error())
		return
	}
	if tokenResp.Error != "" {
		respondError(c, "exchange code for token failed."+tokenResp.Error)
		return
	}
	setTokenCookie(c, &tokenResp)

	// 根据登录来源返回
	switch payload.LoginSource {
	case "web":
		// 浏览器用户 → 重定向
		c.Redirect(http.StatusFound, payload.RedirectURL)
	case "spa", "api":
		// SPA / API → 返回 JSON
		c.JSON(http.StatusOK, gin.H{
			"msg":         "Success",
			"accessToken": tokenResp.AccessToken,
			"idToken":     tokenResp.IdToken,
			"redirect":    payload.RedirectURL,
		})
	default:
		// fallback：根据 Accept header 判断
		accept := c.GetHeader("Accept")
		if strings.Contains(accept, "json") {
			c.JSON(http.StatusOK, gin.H{
				"msg":         "Success",
				"accessToken": tokenResp.AccessToken,
				"idToken":     tokenResp.IdToken,
				"redirect":    payload.RedirectURL,
			})
		} else {
			c.Redirect(http.StatusFound, payload.RedirectURL)
		}
	}
	// user, err := GetUserByToken(tokenResp)
	// if err != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户信息失败"})
	// 	return
	// }
	// c.JSON(http.StatusOK, gin.H{
	// 	"user":    user,
	// 	"payload": payload,
	// })
}
func respondError(c *gin.Context, msg string) {
	loginSource := c.DefaultQuery("source", "web")
	// 判断是否是 web 来源
	if loginSource == "web" {
		c.HTML(http.StatusOK, "error.html", gin.H{
			"title": "Error On Auth",
			"Error": msg,
		})
	} else {
		// 默认 JSON 返回
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
	}
}

// onLogout handles user logout by clearing authentication cookies.
// Parameters:
//
//	c: The Gin context for the current HTTP request.
func onLogout(c *gin.Context) {
	// 1️⃣ 清理本地 session / JWT cookie
	clearCookie(c)

	// 2️⃣ 选择是否重定向到 GitLab logout（彻底退出 GitLab）
	gitlabLogoutURL := config.AuthHost + "/users/sign_out"
	redirectBack := c.DefaultQuery("redirect", "/") // 登出后跳回本系统页面

	// Validate redirectBack against a whitelist to prevent open redirects
	allowedRedirects := []string{"/", "/login", "/dashboard"} // Example whitelist
	isAllowed := false
	for _, allowed := range allowedRedirects {
		if redirectBack == allowed {
			isAllowed = true
			break
		}
	}

	if !isAllowed {
		redirectBack = "/" // Default to a safe URL if not in whitelist
	}

	c.Redirect(http.StatusFound, gitlabLogoutURL+"?redirect_after_sign_out="+url.QueryEscape(redirectBack))
}
