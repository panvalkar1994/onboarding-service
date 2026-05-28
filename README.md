# Onboarding Service

User onboarding API built with **Go**, **Gin**, **PostgreSQL**, **Redis**, and **JWT**. Includes role-based access control (RBAC) with entity-level permissions.

## Features

- Versioned REST API (`/api/v1`)
- Signup & login with JWT authentication
- Bcrypt password hashing
- Role-based permissions (read, write, update, delete per entity)
- Role profile endpoint (user + roles + permissions)
- Admin APIs to list users and manage roles
- Redis-backed JWT logout (token blacklist)
- Docker Compose for local development

## Quick Start

```bash
cp .env.example .env
docker compose up --build
```

API available at `http://localhost:8080`

Web-first signup/login UI (retro vibe — warm palette, bold borders, hard shadows):

- `http://localhost:8080/login` — log in
- `http://localhost:8080/signup` — create account
- `http://localhost:8080/profile` — account dashboard (after auth)

## Use as shared login UI (other services)

Any app can send unauthenticated users to this service. After login, the user is sent back to the original page with a JWT.

### 1. Redirect user to login

When your app has no session, redirect the browser to:

```
http://localhost:8080/login?redirect_uri=<URL-encoded-page-user-was-on>&state=<random>
```

Example — user tried to open `http://myapp.local:3000/dashboard`:

```
http://localhost:8080/login?redirect_uri=http%3A%2F%2Fmyapp.local%3A3000%2Fdashboard&state=abc123
```

`redirect_uri` must use a host listed in `auth.allowed_redirect_hosts` (`configs/config.yaml`).

### 2. Receive token on return

After successful login or signup, the browser is redirected to:

```
http://myapp.local:3000/dashboard?token=<JWT>&state=abc123
```

Your app should:

1. Read `token` (and verify `state` if you sent one)
2. Store the token (e.g. `localStorage` or your session layer)
3. Remove `token` and `state` from the URL (`history.replaceState`)
4. Use `Authorization: Bearer <token>` on API calls to your backend (or validate JWT if shared secret)

### 3. JavaScript helper (optional)

Include from this service:

```html
<script src="http://localhost:8080/static/js/onboarding-auth-client.js"></script>
<script>
  OnboardingAuth.requireLogin({ loginBaseUrl: "http://localhost:8080" });
</script>
```

`requireLogin()` redirects to login when needed and handles the callback query params automatically.

### Gin middleware (Go apps)

Import the helper from this module in any Gin service:

```go
import "onboarding-service/pkg/onboardingauth"

r.GET("/dashboard", onboardingauth.RequireAuth(onboardingauth.Config{
    LoginURL:  "http://localhost:8080/login",
    JWTSecret: "change-me-in-production", // same as onboarding jwt.secret
}), yourHandler)
```

What it does:

1. No session → redirect browser to onboarding `/login?redirect_uri=<current-url>&state=...`
2. After login → onboarding redirects back with `?token=...&state=...`
3. Middleware validates JWT, sets cookie, strips token from URL, continues to your handler
4. `Accept: application/json` requests get `401` instead of redirect (for APIs)

Claims in handlers:

```go
claims, ok := onboardingauth.ClaimsFromContext(c)
```

Runnable example:

```bash
# terminal 1
go run . server --auto-migrate

# terminal 2 — add host "localhost" is already allowed; example uses :3000
go run ./examples/gin-service
open http://localhost:3000/dashboard
```

### API fields

Login/signup JSON body may include:

```json
{
  "email": "user@example.com",
  "password": "secret",
  "redirect_uri": "http://myapp.local:3000/dashboard",
  "state": "abc123"
}
```

Response includes `redirect_url` when `redirect_uri` is valid:

```json
{
  "token": "...",
  "user": { ... },
  "redirect_url": "http://myapp.local:3000/dashboard?token=...&state=abc123"
}
```

Default admin (from docker-compose):
- Email: `admin@example.com`
- Password: `Admin@12345`

## API Endpoints

### Auth (public)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/auth/signup` | Register a new user |
| POST | `/api/v1/auth/login` | Login and receive JWT |
| POST | `/api/v1/auth/logout` | Revoke JWT (requires auth) |

### Profile (authenticated)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/profile` | Get role profile (user + roles + permissions) |

### Admin (requires permissions)

| Method | Path | Permission | Description |
|--------|------|------------|-------------|
| GET | `/api/v1/admin/users` | user:read | List all users |
| GET | `/api/v1/admin/users/:id` | user:read | Get user role profile |
| PUT | `/api/v1/admin/users/:id/roles` | user:update | Assign roles to user |
| GET | `/api/v1/admin/roles` | role:read | List all roles |
| GET | `/api/v1/admin/permissions` | permission:read | List all permissions |

### Health

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |

## Example Requests

### Signup

```bash
curl -X POST http://localhost:8080/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "username": "johndoe",
    "password": "SecurePass123"
  }'
```

### Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "SecurePass123"
  }'
```

### Role Profile

```bash
curl http://localhost:8080/api/v1/profile \
  -H "Authorization: Bearer <token>"
```

### Admin: List Users

```bash
curl http://localhost:8080/api/v1/admin/users \
  -H "Authorization: Bearer <admin-token>"
```

### Admin: Assign Roles

```bash
curl -X PUT http://localhost:8080/api/v1/admin/users/2/roles \
  -H "Authorization: Bearer <admin-token>" \
  -H "Content-Type: application/json" \
  -d '{"role_ids": [1, 2]}'
```

## Local Development (without Docker)

1. Start PostgreSQL and Redis locally
2. Copy env file: `cp .env.example .env`
3. Run migrations:

```bash
go mod tidy
go run . migrate up
```

4. Start server:

```bash
go run . server
```

## Project Structure

```
main.go              # Application entrypoint
cmd/                 # Cobra commands (root/server/migrate)
configs/             # config.yaml (viper)
migrations/          # golang-migrate compatible SQL migrations
internal/
  bootstrap/         # Admin seed on startup
  config/            # Environment configuration
  database/          # Postgres, Redis, migrations
  dto/               # Request/response types
  handler/           # HTTP handlers
  middleware/        # JWT auth & RBAC middleware
  models/            # Domain models
  repository/        # Data access layer
  routes/            # Route definitions
  server/            # HTTP server bootstrap
  service/           # Business logic
```

## RBAC Model

- **Users** have many **Roles**
- **Roles** have many **Permissions**
- **Permissions** are scoped to an **entity** + **action** (read, write, update, delete)
- Default roles: `admin` (full access), `user` (user:read only)
- New signups receive the `user` role automatically

## Environment Variables

See `.env.example` for all configuration options.

## CLI Usage

Commands are generated with [cobra-cli](https://github.com/spf13/cobra-cli):

```bash
# bootstrap (already done in this repo)
cobra-cli init --viper
cobra-cli add server
cobra-cli add migrate
# subcommands (up, down, steps, force) are grouped in cmd/migrate.go
```

Run:

```bash
go run . --help
go run . server
go run . server --auto-migrate
go run . migrate up
go run . migrate down
go run . migrate steps --count 1
go run . migrate steps --count -1
go run . migrate force --version 1
```

## Docker

Image build follows the same pattern as [url-shortner](https://github.com/panvalkar1994/url-shortner):

- Multi-stage build (`golang` builder + `alpine` runtime)
- Binary built from repo root: `go build -o onboarding-service .`
- `configs/` and `migrations/` copied into the runtime image
- Container starts with: `./onboarding-service server --auto-migrate`

```bash
cp .env.example .env
docker compose up --build
```
