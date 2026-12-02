# Go API Backend

Start PostgreSQL and Redis:

```powershell
cd back
docker compose up -d postgres redis
```

Run:

```powershell
cd back
copy .env.example .env
# Load variables in PowerShell, for example:
Get-Content .env | ForEach-Object { if ($_ -match '^([^#][^=]+)=(.*)$') { [Environment]::SetEnvironmentVariable($Matches[1], $Matches[2], 'Process') } }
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
