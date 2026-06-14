# PapersAgent

React + TypeScript + Vite frontend with a Go Gin backend. User management with JWT auth, MySQL storage, and Redis caching.

## Project Structure

```text
.
├── backend/
│   ├── cmd/server/main.go              # entry point
│   ├── internal/
│   │   ├── common/                     # infrastructure (MySQL, Redis)
│   │   ├── config/                     # viper config loading
│   │   ├── handler/                    # HTTP handlers
│   │   ├── middleware/                 # CORS, rate limit, auth, logger
│   │   ├── model/                      # data models
│   │   ├── repository/                 # data access layer
│   │   ├── router/                     # route setup
│   │   └── service/                    # business logic
│   ├── config.yaml                     # default configuration
│   ├── go.mod
│   └── go.sum
└── frontend/
    ├── src/
    │   ├── api/                        # typed fetch client
    │   ├── components/                 # shared components (Layout, ProtectedRoute)
    │   ├── contexts/                   # AuthContext
    │   ├── hooks/                      # custom hooks (useAuth, useHealth)
    │   ├── pages/                      # page components
    │   ├── types/                      # TypeScript types
    │   ├── App.tsx                     # router setup
    │   └── main.tsx                    # entry point
    ├── index.html
    ├── package.json
    └── vite.config.ts
```

## Requirements

- Go 1.25+
- Node.js 24+
- npm 11+
- MySQL 8.0+
- Redis 7.0+

## Quick Start

### 1. Start MySQL and Redis

Ensure MySQL and Redis are running. Create a MySQL database:

```sql
CREATE DATABASE papers_agent CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 2. Backend

```bash
cd backend
# edit config.yaml to match your MySQL/Redis credentials
go mod tidy
go run ./cmd/server/
```

The API runs on `http://localhost:8080` by default.

### 3. Frontend

```bash
cd frontend
npm install
npm run dev
```

The Vite dev server runs on `http://localhost:5173` and proxies `/api` to the backend.

## API Endpoints

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | /api/health | No | Health check |
| GET | /api/ping | No | Ping |
| POST | /api/auth/register | No | Register |
| POST | /api/auth/login | No | Login (returns JWT) |
| GET | /api/auth/profile | Yes | Get current user |
| PUT | /api/auth/profile | Yes | Update current user |
| GET | /api/admin/users | Admin | List users |
| GET | /api/admin/users/:id | Admin | Get user |
| PUT | /api/admin/users/:id | Admin | Update user |
| DELETE | /api/admin/users/:id | Admin | Delete user |

## Configuration

Backend configuration is loaded from `backend/config.yaml`. All values can be overridden with environment variables (e.g. `SERVER_PORT=9090`, `JWT_SECRET=mysecret`).

## Verification

```bash
# Backend
cd backend
go test ./...
go build ./...

# Frontend
cd frontend
npm run build
```
