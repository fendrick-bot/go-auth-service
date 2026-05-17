# Go Auth Service

Go Auth Service is a Gin-based authentication API written in Go. It supports email/password registration and login, JWT access tokens, Redis-backed refresh/reset/verification tokens, SendGrid email delivery, role-based route protection, and optional Google/GitHub OAuth login.

## Features

- User registration and login with bcrypt password hashing
- JWT access tokens with role claims
- Refresh token flow backed by Redis
- Password reset and email verification emails through SendGrid
- Redis email queue with retry and dead-letter handling
- Role-based middleware for protected routes
- Optional Google and GitHub OAuth callbacks
- Basic login page served from `/login`

## Project Structure

```text
cmd/server/                 Application entrypoint
internal/config/            Environment and database configuration
internal/handlers/          HTTP handlers
internal/middlewares/       JWT and role authorization middleware
internal/models/            Request and persistence models
internal/repository/        PostgreSQL and Redis repositories
internal/routes/            Route registration
internal/services/          Business logic
internal/templates/         Page and email templates
internal/static/            Static assets for pages
migrations/                 Bun table creation helpers
pkg/email_queue/            Redis-backed email queue worker
temp-database/              Older in-memory store prototype
```

## Requirements

- Go 1.24 or newer
- PostgreSQL
- Redis
- SendGrid account and API key for email delivery
- Google/GitHub OAuth apps if you want social login

## Environment

The current application expects a `.env` file to exist at the project root.

```env
PORT=8080
DATABASE_URL=postgres://postgres:postgres@localhost:5432/go_auth_service?sslmode=disable
JWTSECRET=replace-with-a-long-random-secret

SENDGRID_SENDER_NAME=Go Auth
SENDGRID_SENDER_EMAIL=no-reply@example.com
SENDGRID_API_KEY=

GOOGLE_CLIENT_ID=
GOOGLE_CLIENT_SECRET=
GOOGLE_REDIRECT_URL=http://localhost:8080/auth/callback/google

GITHUB_CLIENT_ID=
GITHUB_CLIENT_SECRET=
GITHUB_REDIRECT_URL=http://localhost:8080/auth/callback/github
```

Redis is currently configured in code as `localhost:6379`.

## Setup

1. Install Go dependencies:

```bash
go mod download
```

2. Start PostgreSQL and Redis.

Using Docker is one option:

```bash
docker run --name go-auth-postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=go_auth_service -p 5432:5432 -d postgres:16
docker run --name go-auth-redis -p 6379:6379 -d redis:7
```

3. Create the required PostgreSQL tables.

The repository has a `migrations.Init(db)` helper, but the server entrypoint does not call it yet. Until a migration command is wired in, create the tables manually:

```sql
CREATE TABLE IF NOT EXISTS users (
  id TEXT PRIMARY KEY,
  username TEXT NOT NULL,
  email TEXT UNIQUE NOT NULL,
  password TEXT NOT NULL,
  role TEXT NOT NULL,
  is_verified BOOLEAN DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS tokens (
  id TEXT PRIMARY KEY,
  token TEXT NOT NULL,
  email TEXT NOT NULL,
  type TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL
);
```

4. Create `.env` using the variables above.

5. Run the server:

```bash
go run ./cmd/server
```

The API should be available at:

```text
http://localhost:8080
```

## API Routes

| Method | Route | Description |
| --- | --- | --- |
| `GET` | `/login` | Login page |
| `POST` | `/auth/register` | Register with email, password, and username |
| `POST` | `/auth/login` | Login and receive access/refresh tokens |
| `GET` | `/auth/me` | Get current JWT profile |
| `POST` | `/auth/refresh-token` | Exchange refresh token for a new access token |
| `POST` | `/auth/request-reset` | Request password reset email |
| `POST` | `/auth/reset-password` | Reset password with token |
| `POST` | `/auth/request-email-verification` | Request verification email |
| `POST` | `/auth/verify-email` | Verify email with token |
| `GET` | `/auth/admin-only` | Protected admin-only test route |
| `GET` | `/auth/user-or-admin` | Protected user/admin test route |
| `GET` | `/auth/login/google` | Start Google OAuth login |
| `GET` | `/auth/callback/google` | Google OAuth callback |
| `GET` | `/auth/login/github` | Start GitHub OAuth login |
| `GET` | `/auth/callback/github` | GitHub OAuth callback |

## Example Requests

Register:

```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123","user_name":"demo"}'
```

Login:

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

Get profile:

```bash
curl http://localhost:8080/auth/me \
  -H "Authorization: Bearer <access_token>"
```

Refresh access token:

```bash
curl -X POST http://localhost:8080/auth/refresh-token \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"<refresh_token>"}'
```

## Development Notes

- Redis must be running before the server starts because startup initializes the Redis client and email workers.
- SendGrid settings are required for reset and verification emails to send successfully.
- OAuth routes require matching redirect URLs in the Google/GitHub developer consoles.
- The current code stores operational auth tokens in Redis, while the `tokens` model and table remain from an earlier database-backed approach.
- The `temp-database` folder is an older in-memory implementation and is not used by the current runtime.
