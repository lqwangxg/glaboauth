# glaboauth - GitLab OAuth2 Gateway

[日本語](README_jp.md) | [简体中文](README_cn.md)


`glaboauth` is a Go-based OAuth2 gateway designed to integrate with GitLab for authentication and API protection. It acts as a proxy, handling the OAuth2 authorization code flow, JWT validation, and token management, allowing your applications to securely interact with GitLab without directly managing complex OAuth2 logic.

## Features

*   **OAuth2 Authorization Code Flow:** Seamlessly redirects users to GitLab for authentication and handles the callback to exchange the authorization code for tokens.
*   **JWT (ID Token) Validation:** Validates ID Tokens issued by GitLab using JWKS (JSON Web Key Set) for secure authentication.
*   **Refresh Token Management:** Automatically refreshes access tokens using refresh tokens to maintain user sessions.
*   **Cookie-Based Session:** Manages user sessions using secure HTTP-only cookies.
*   **API Endpoint Protection:** Protects API endpoints by requiring a valid JWT in the `Authorization` header.
*   **CORS Configuration:** Configurable Cross-Origin Resource Sharing to allow requests from specified domains.
*   **Middleware:** Includes Request ID generation and basic metrics logging.
*   **Docker Support:** Provides a `Dockerfile` for easy containerization and deployment.

## Getting Started

These instructions will get you a copy of the project up and running on your local machine for development and testing purposes.

### Prerequisites

*   [Go](https://golang.org/doc/install) (version 1.13 or higher)
*   [Git](https://git-scm.com/downloads)
*   [Docker](https://www.docker.com/get-started) (optional, for containerized deployment)

### Cloning the Repository

```bash
git clone gitlab.host.local/go/glaboauth
cd glaboauth
```

### Configuration

`glaboauth` is configured via environment variables. You can create a `.env` file in the project root to manage these variables.

Here's an example `.env` file:

```dotenv
# Application Settings
BASE_URL=http://localhost:3000
PORT=3000
TOKEN_TIMEOUT=54000 # 15 hours (3600s * 15)
CORS_DOMAINS=http://localhost:3000,http://your-frontend-app.com

# GitLab OAuth2 Settings
OAUTH_CLINET_ID=YOUR_GITLAB_CLIENT_ID
OAUTH_CLINET_SECRET=YOUR_GITLAB_CLIENT_SECRET
OAUTH_HOST=https://gitlab.host.local # Your GitLab instance URL
OAUTH_AUTH_URI=/oauth/authorize
OAUTH_TOKEN_URI=/oauth/token
OAUTH_USERINFO_URI=/oauth/userinfo
OAUTH_API_URI=/api/v4
OAUTH_KEYS_URI=/oauth/discovery/keys
OAUTH_SCOPES_OIDC=openid profile email
OAUTH_SCOPES_API=read_user
OAUTH_UID=username
OAUTH_CALLBACK_URI=/oauth/callback
```

**Note:** Replace `YOUR_GITLAB_CLIENT_ID` and `YOUR_GITLAB_CLIENT_SECRET` with your actual GitLab OAuth2 application credentials. You will need to register an OAuth2 application in your GitLab instance and configure the `Redirect URI` to `http://localhost:3000/oauth/callback` (or your deployed `BASE_URL/oauth/callback`).

### Running the Application

#### Locally

To run the application directly on your machine:

```bash
go run main.go *.go
```

The application will start on the port specified in your `.env` file (default: `3000`).

#### With Docker

To build and run the application using Docker:

```bash
docker build -t glaboauth .
docker run -p 3000:3000 --env-file ./.env glaboauth
```

Ensure your `.env` file is present in the directory where you run the `docker run` command, or pass environment variables individually using `-e` flags.

## Usage

### Web Flow (Browser)

1.  Navigate to `http://localhost:3000/` in your web browser.
2.  If not authenticated, you will be redirected to GitLab for login.
3.  After successful authentication, you will be redirected back to `http://localhost:3000/`, and your JWT will be displayed on the page.

### API Access

To access protected API endpoints (e.g., `/api/data`), you need to include the JWT in the `Authorization` header:

```bash
curl -H "Authorization: Bearer <YOUR_JWT_TOKEN>" http://127.0.0.1:3000/api/data
```

Replace `<YOUR_JWT_TOKEN>` with the actual JWT obtained from the web flow.

### Endpoints

*   `/`: Main service page, displays JWT after authentication.
*   `/oauth/callback`: OAuth2 callback endpoint (handled internally).
*   `/logout`: Clears authentication cookies and redirects to GitLab logout.
*   `/error`: Displays error messages.
*   `/api/data`: An example protected API endpoint.

## Dependencies

The project uses the following Go modules:

*   `github.com/caarlos0/env/v11`: For parsing environment variables into structs.
*   `github.com/gin-contrib/cors`: Gin middleware for CORS.
*   `github.com/gin-gonic/gin`: Web framework for building HTTP services.
*   `github.com/google/uuid`: For generating UUIDs (used for request IDs).
*   `github.com/joho/godotenv`: For loading environment variables from `.env` files.
*   `github.com/lestrrat-go/jwx/jwk`: For fetching and parsing JSON Web Key Sets.
*   `github.com/lestrrat-go/jwx/jwt`: For parsing and validating JSON Web Tokens.

## License

This project is licensed under the MIT License - see the LICENSE file for details.
