package main

// Config holds the application's configuration parameters, loaded from environment variables.
type Config struct {
	BaseUrl      string `env:"BASE_URL" envDefault:"http://localhost:3000" `
	Port         string `env:"PORT" envDefault:"3000" `
	TokenTimeOut string `env:"TOKEN_TIMEOUT" envDefault:"54000" ` //3600s*15=15h
	CorsDomains  string `env:"CORS_DOMNAINS" envDefault:"*"`

	ClientID     string `env:"OAUTH_CLINET_ID"`
	ClientSecret string `env:"OAUTH_CLINET_SECRET"`
	AuthHost     string `env:"OAUTH_HOST"`
	AuthorizeUrl string `env:"OAUTH_AUTH_URI"`
	AuthTokenUrl string `env:"OAUTH_TOKEN_URI"`
	UserInfoURL  string `env:"OAUTH_USERINFO_URI"`
	AuthApiUrl   string `env:"OAUTH_API_URI"`
	AuthKeysUrl  string `env:"OAUTH_KEYS_URI"`
	ScopesOIDC   string `env:"OAUTH_SCOPES_OIDC" envDefault:"openid"`
	ScopesAPI    string `env:"OAUTH_SCOPES_API" envDefault:"read_user"`
	Uid          string `env:"OAUTH_UID" envDefault:"username"`
	CallbackUrl  string `env:"OAUTH_CALLBACK_URI" envDefault:"/oauth/callback"`
}
type AuthUrl struct {
	AuthorizeUrl string
	AuthTokenUrl string
	AuthApiUrl   string
	AuthKeysUrl  string
	CallbackUrl  string
	UserInfoUrl  string
}

type StatePayload struct {
	LoginSource string `json:"loginSource"`
	RedirectURL string `json:"redirectUrl"`
	Ts          int64  `json:"ts"`
}
type TokenResponse struct {
	AccessToken      string `json:"access_token"`
	IdToken          string `json:"id_token"`
	RefreshToken     string `json:"refresh_token"`
	ExpiresIn        int    `json:"expires_in"`
	TokenType        string `json:"token_type"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}
