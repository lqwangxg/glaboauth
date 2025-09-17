# glaboauth - GitLab OAuth2 ゲートウェイ

[English](README.md) | [简体中文](README_cn.md)

`glaboauth` は、GitLab と統合して認証および API 保護を行うために設計された Go ベースの OAuth2 ゲートウェイです。これはプロキシとして機能し、OAuth2 認証コードフロー、JWT 検証、およびトークン管理を処理することで、アプリケーションが複雑な OAuth2 ロジックを直接管理することなく GitLab と安全にやり取りできるようにします。

## 機能

*   **OAuth2 認証コードフロー:** ユーザーを GitLab にシームレスにリダイレクトして認証を行い、コールバックを処理して認証コードをトークンと交換します。
*   **JWT (ID トークン) 検証:** JWKS (JSON Web Key Set) を使用して GitLab が発行した ID トークンを検証し、安全な認証を実現します。
*   **リフレッシュトークン管理:** リフレッシュトークンを使用してアクセストークンを自動的に更新し、ユーザーセッションを維持します。
*   **Cookie ベースのセッション:** 安全な HTTP 専用 Cookie を使用してユーザーセッションを管理します。
*   **API エンドポイント保護:** `Authorization` ヘッダーに有効な JWT を要求することで、API エンドポイントを保護します。
*   **CORS 設定:** 指定されたドメインからのリクエストを許可するように Cross-Origin Resource Sharing を構成できます。
*   **ミドルウェア:** リクエスト ID 生成と基本的なメトリクスロギングが含まれています。
*   **Docker サポート:** コンテナ化とデプロイを容易にする `Dockerfile` を提供します。

## はじめに

これらの手順に従うと、開発およびテスト目的でプロジェクトのコピーをローカルマシンで実行できます。

### 前提条件

*   [Go](https://golang.org/doc/install) (バージョン 1.13 以降)
*   [Git](https://git-scm.com/downloads)
*   [Docker](https://www.docker.com/get-started) (オプション、コンテナ化されたデプロイ用)

### リポジトリのクローン

```bash
git clone gitlab.host.local/go/glaboauth
cd glaboauth
```

### 設定

`glaboauth` は環境変数によって構成されます。プロジェクトのルートに `.env` ファイルを作成して、これらの変数を管理できます。

`.env` ファイルの例を次に示します。

```dotenv
# アプリケーション設定
BASE_URL=http://localhost:3000
PORT=3000
TOKEN_TIMEOUT=54000 # 15 時間 (3600 秒 * 15)
CORS_DOMAINS=http://localhost:3000,http://your-frontend-app.com

# GitLab OAuth2 設定
OAUTH_CLINET_ID=YOUR_GITLAB_CLIENT_ID
OAUTH_CLINET_SECRET=YOUR_GITLAB_CLIENT_SECRET
OAUTH_HOST=https://gitlab.host.local # GitLab インスタンスの URL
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

**注:** `YOUR_GITLAB_CLIENT_ID` と `YOUR_GITLAB_CLIENT_SECRET` を実際の GitLab OAuth2 アプリケーションの資格情報に置き換えてください。GitLab インスタンスで OAuth2 アプリケーションを登録し、`Redirect URI` を `http://localhost:3000/oauth/callback` (またはデプロイされた `BASE_URL/oauth/callback`) に構成する必要があります。

### アプリケーションの実行

#### ローカルで

マシンで直接アプリケーションを実行するには：

```bash
go run main.go *.go
```

アプリケーションは、`.env` ファイルで指定されたポート (デフォルト: `3000`) で起動します。

#### Docker を使用して

Docker を使用してアプリケーションをビルドおよび実行するには：

```bash
docker build -t glaboauth .
docker run -p 3000:3000 --env-file ./.env glaboauth
```

`docker run` コマンドを実行するディレクトリに `.env` ファイルがあることを確認するか、`-e` フラグを使用して環境変数を個別に渡します。

## 使用方法

### Web フロー (ブラウザ)

1.  Web ブラウザで `http://localhost:3000/` にアクセスします。
2.  認証されていない場合、ログインのために GitLab にリダイレクトされます。
3.  認証が成功すると、`http://localhost:3000/` にリダイレクトされ、JWT がページに表示されます。

### API アクセス

保護された API エンドポイント (例: `/api/data`) にアクセスするには、`Authorization` ヘッダーに JWT を含める必要があります。

```bash
curl -H "Authorization: Bearer <YOUR_JWT_TOKEN>" http://127.0.0.1:3000/api/data
```

`<YOUR_JWT_TOKEN>` を Web フローから取得した実際の JWT に置き換えてください。

### エンドポイント

*   `/`: メインサービスページ、認証後に JWT を表示します。
*   `/oauth/callback`: OAuth2 コールバックエンドポイント (内部で処理されます)。
*   `/logout`: 認証 Cookie をクリアし、GitLab ログアウトにリダイレクトします。
*   `/error`: エラーメッセージを表示します。
*   `/api/data`: 保護された API エンドポイントの例。

## 依存関係

このプロジェクトは、次の Go モジュールを使用しています。

*   `github.com/caarlos0/env/v11`: 環境変数を構造体に解析するため。
*   `github.com/gin-contrib/cors`: CORS 用の Gin ミドルウェア。
*   `github.com/gin-gonic/gin`: HTTP サービスを構築するための Web フレームワーク。
*   `github.com/google/uuid`: UUID を生成するため (リクエスト ID に使用)。
*   `github.com/joho/godotenv`: `.env` ファイルから環境変数をロードするため。
*   `github.com/lestrrat-go/jwx/jwk`: JSON Web Key Set をフェッチおよび解析するため。
*   `github.com/lestrrat-go/jwx/jwt`: JSON Web トークンを解析および検証するため。

## ライセンス

このプロジェクトは MIT ライセンスの下でライセンスされています。詳細については LICENSE ファイルを参照してください。
