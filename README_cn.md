# glaboauth - GitLab OAuth2 网关

[English](README.md) | [日本語](README_jp.md)

`glaboauth` 是一个基于 Go 的 OAuth2 网关，旨在与 GitLab 集成以进行身份验证和 API 保护。它充当代理，处理 OAuth2 授权码流、JWT 验证和令牌管理，使您的应用程序能够安全地与 GitLab 交互，而无需直接管理复杂的 OAuth2 逻辑。

## 功能

*   **OAuth2 授权码流：** 无缝地将用户重定向到 GitLab 进行身份验证，并处理回调以将授权码交换为令牌。
*   **JWT (ID 令牌) 验证：** 使用 JWKS (JSON Web Key Set) 验证 GitLab 颁发的 ID 令牌，以实现安全身份验证。
*   **刷新令牌管理：** 使用刷新令牌自动刷新访问令牌，以维护用户会话。
*   **基于 Cookie 的会话：** 使用安全的 HTTP-only Cookie 管理用户会话。
*   **API 端点保护：** 通过要求 `Authorization` 标头中包含有效的 JWT 来保护 API 端点。
*   **CORS 配置：** 可配置的跨域资源共享，以允许来自指定域的请求。
*   **中间件：** 包括请求 ID 生成和基本指标日志记录。
*   **Docker 支持：** 提供 `Dockerfile` 以方便容器化和部署。

## 入门

这些说明将帮助您在本地计算机上启动并运行项目副本，以进行开发和测试。

### 先决条件

*   [Go](https://golang.org/doc/install) (版本 1.13 或更高版本)
*   [Git](https://git-scm.com/downloads)
*   [Docker](https://www.docker.com/get-started) (可选，用于容器化部署)

### 克隆存储库

```bash
git clone gitlab.host.local/go/glaboauth
cd glaboauth
```

### 配置

`glaboauth` 通过环境变量进行配置。您可以在项目根目录中创建 `.env` 文件来管理这些变量。

以下是一个 `.env` 文件示例：

```dotenv
# 应用程序设置
BASE_URL=http://localhost:3000
PORT=3000
TOKEN_TIMEOUT=54000 # 15 小时 (3600 秒 * 15)
CORS_DOMAINS=http://localhost:3000,http://your-frontend-app.com

# GitLab OAuth2 设置
OAUTH_CLINET_ID=YOUR_GITLAB_CLIENT_ID
OAUTH_CLINET_SECRET=YOUR_GITLAB_CLIENT_SECRET
OAUTH_HOST=https://gitlab.host.local # 您的 GitLab 实例 URL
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

**注意：** 将 `YOUR_GITLAB_CLIENT_ID` 和 `YOUR_GITLAB_CLIENT_SECRET` 替换为您的实际 GitLab OAuth2 应用程序凭据。您需要在 GitLab 实例中注册一个 OAuth2 应用程序，并将 `Redirect URI` 配置为 `http://localhost:3000/oauth/callback` (或您部署的 `BASE_URL/oauth/callback`)。

### 运行应用程序

#### 本地

要在您的机器上直接运行应用程序：

```bash
go run main.go *.go
```

应用程序将在 `.env` 文件中指定的端口 (默认值: `3000`) 上启动。

#### 使用 Docker

要使用 Docker 构建和运行应用程序：

```bash
docker build -t glaboauth .
docker run -p 3000:3000 --env-file ./.env glaboauth
```

确保您的 `.env` 文件位于运行 `docker run` 命令的目录中，或者使用 `-e` 标志单独传递环境变量。

## 用法

### Web 流程 (浏览器)

1.  在您的 Web 浏览器中导航到 `http://localhost:3000/`。
2.  如果未进行身份验证，您将被重定向到 GitLab 进行登录。
3.  成功进行身份验证后，您将被重定向回 `http://localhost:3000/`，并且您的 JWT 将显示在页面上。

### API 访问

要访问受保护的 API 端点 (例如，`/api/data`)，您需要在 `Authorization` 标头中包含 JWT：

```bash
curl -H "Authorization: Bearer <YOUR_JWT_TOKEN>" http://127.0.0.1:3000/api/data
```

将 `<YOUR_JWT_TOKEN>` 替换为从 Web 流程中获取的实际 JWT。

### 端点

*   `/`: 主服务页面，身份验证后显示 JWT。
*   `/oauth/callback`: OAuth2 回调端点 (内部处理)。
*   `/logout`: 清除身份验证 Cookie 并重定向到 GitLab 注销。
*   `/error`: 显示错误消息。
*   `/api/data`: 受保护 API 端点的示例。

## 依赖项

该项目使用以下 Go 模块：

*   `github.com/caarlos0/env/v11`: 用于将环境变量解析为结构体。
*   `github.com/gin-contrib/cors`: 用于 CORS 的 Gin 中间件。
*   `github.com/gin-gonic/gin`: 用于构建 HTTP 服务的 Web 框架。
*   `github.com/google/uuid`: 用于生成 UUID (用于请求 ID)。
*   `github.com/joho/godotenv`: 用于从 `.env` 文件加载环境变量。
*   `github.com/lestrrat-go/jwx/jwk`: 用于获取和解析 JSON Web Key Set。
*   `github.com/lestrrat-go/jwx/jwt`: 用于解析和验证 JSON Web 令牌。

## 许可证

本项目根据 MIT 许可证获得许可 - 有关详细信息，请参阅 LICENSE 文件。
