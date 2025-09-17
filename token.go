package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lestrrat-go/jwx/jwk"
	"github.com/lestrrat-go/jwx/jwt"
)

// exchangeCodeForToken exchanges an authorization code for an OAuth access token with the provider.
// Parameters:
//
//	code: The authorization code received from the OAuth provider.
//	state: The state parameter received from the OAuth provider.
//
// Returns:
//
//	An OAuth struct containing the access token and other details, or an error if the request fails.
func exchangeCodeForToken(auth_code string, origin_state string) (TokenResponse, error) {
	client := &http.Client{}
	// Prevent automatic redirects to handle OAuth provider responses manually.
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}
	// get idToekn by code which from OAuth Provider and origin state.
	values := url.Values{}
	values.Add("client_id", config.ClientID)
	values.Add("client_secret", config.ClientSecret)
	values.Add("code", auth_code)
	values.Add("state", origin_state)
	values.Add("grant_type", "authorization_code")
	values.Add("redirect_uri", AUrl.CallbackUrl)

	req, err := http.NewRequest("POST", AUrl.AuthTokenUrl, strings.NewReader(values.Encode()))
	tokenResp := TokenResponse{}

	if err != nil {
		return tokenResp, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return tokenResp, err
	}
	defer resp.Body.Close()

	// Decode the JSON response into the OAuth struct.
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return tokenResp, err
	}
	return tokenResp, nil
}

func validateIDTokenFromCookie(c *gin.Context) bool {
	idToken, err := c.Cookie("gateway_id_token")
	if err == nil && idToken != "" {
		_, err := validateIDToken(idToken)
		if err == nil {
			return true
		}

		refreshToken, err := c.Cookie("refresh_token")
		if err == nil && refreshToken != "" {
			if RefreshToken(c, refreshToken) {
				return true
			}
		}
	}
	return false
}

func validateIDToken(tokenString string) (map[string]interface{}, error) {
	keySet, err := jwk.Fetch(context.Background(), AUrl.AuthKeysUrl)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch jwks: %w", err)
	}

	token, err := jwt.Parse([]byte(tokenString),
		jwt.WithKeySet(keySet),
		jwt.WithValidate(true),
		jwt.WithIssuer(config.AuthHost),
		jwt.WithAudience(config.ClientID),
		jwt.WithAcceptableSkew(5*time.Second))
	if err != nil {
		return nil, fmt.Errorf("invalid jwt: %w", err)
	}

	return token.PrivateClaims(), nil
}

func RefreshByToken(refreshToken string) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("refresh_token", refreshToken)
	data.Set("client_id", config.ClientID)
	data.Set("client_secret", config.ClientSecret)

	req, err := http.NewRequest("POST", AUrl.AuthTokenUrl, bytes.NewBufferString(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, err
	}
	return &tokenResp, nil
}

func RefreshToken(c *gin.Context, oldRefreshToken string) bool {
	tokenResp, err := RefreshByToken(oldRefreshToken)
	if err == nil {
		// 更新 cookie
		setTokenCookie(c, tokenResp)
		return true
	}
	return false
}
