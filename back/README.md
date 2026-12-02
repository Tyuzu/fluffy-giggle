# Go API Backend

Start PostgreSQL and Redis:

```powershell
cd back
docker compose up -d postgres redis
```

Restore environment setup instructions:

```powershell
cd back
copy .env.example .env
go run ./cmd/server
```

Run:

```powershell
cd back
go run ./cmd/server
```

Endpoints:

- `POST /api/auth/signup`
- `POST /api/auth/login`
- `POST /api/auth/refresh`
- `POST /api/auth/logout`
- `GET /api/auth/me`
- `GET /api/chat/rooms/:roomId/messages`

PostgreSQL stores users. Redis stores refresh-session keys. JWT access tokens are short-lived; refresh tokens are opaque, hashed, rotating values stored in Redis and delivered in HTTP-only cookies.

Environment variables are loaded automatically from `.env` using godotenv. SQL files in `migrations/` are embedded and applied once at startup, tracked in `schema_migrations`. Set `CORS_ORIGINS` to a comma-separated list of allowed frontend origins.
