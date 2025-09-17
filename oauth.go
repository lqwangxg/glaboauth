package main

import (
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
)

// OAuth/API Interaction Functions
// getAuthUrl constructs the full authorization URL for the OAuth provider.
// Parameters:
//
//	state: A string representing the application state to be included in the authorization request.
//	scope: A string representing the requested OAuth scopes.
//
// Returns:
//
//	The complete authorization URL as a string.
func getAuthUrl(state string, scope string) string {
	u, _ := url.Parse(AUrl.AuthorizeUrl)
	q := u.Query()
	q.Set("client_id", config.ClientID)
	q.Set("redirect_uri", AUrl.CallbackUrl)
	q.Set("response_type", "code")
	q.Set("scope", scope)
	q.Set("state", state)

	u.RawQuery = q.Encode()
	authUrl := u.String()
	return authUrl
}

func redirectToOAuth(c *gin.Context) {
	loginSource := c.DefaultQuery("source", "web")
	//web页面执行跳转到OAuth认证页面，要求授权后，通过回调url，跳转到目标页面
	state := GenerateState(loginSource, c.Request.RequestURI)
	// 页面 → 跳转 GitLab OAuth2， 要求授权
	authorizeURL := getAuthUrl(state, config.ScopesOIDC)
	c.Redirect(http.StatusFound, authorizeURL) // 302 跳转
}
