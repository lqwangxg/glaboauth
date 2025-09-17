package main

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func getDomain(c *gin.Context) string {
	domainHost := c.Request.Host
	indexes := strings.Split(domainHost, ":")
	if len(indexes) > 1 {
		domainHost = indexes[0]
	}
	return domainHost
}

func clearCookie(c *gin.Context) {
	domain := getDomain(c)
	// Clear the main authentication cookie.
	c.SetCookie("gateway_access_token", "", -1, "/", domain, true, true) // Secure and HttpOnly
	c.SetCookie("gateway_id_token", "", -1, "/", domain, true, true)     // Secure and HttpOnly
	c.SetCookie("refresh_token", "", -1, "/", domain, true, true)        // Secure and HttpOnly
}

func setTokenCookie(c *gin.Context, tokenResp *TokenResponse) {
	domain := getDomain(c)
	timeout := 600 // Default timeout
	// Parse the cookie timeout from configuration, defaulting to 600 seconds if parsing fails.
	if v, err := strconv.Atoi(config.TokenTimeOut); err == nil {
		timeout = v
	}

	// Set authentication cookies for the root domain.
	c.SetCookie("gateway_access_token", tokenResp.AccessToken, timeout, "/", domain, true, true) // Secure and HttpOnly
	c.SetCookie("gateway_id_token", tokenResp.IdToken, timeout, "/", domain, true, true)         // Secure and HttpOnly
	c.SetCookie("gateway_refresh_token", tokenResp.RefreshToken, timeout, "/", domain, true, true) // Secure and HttpOnly
	c.SetCookie("refresh_token", tokenResp.RefreshToken, timeout, "/", domain, true, true)
}
