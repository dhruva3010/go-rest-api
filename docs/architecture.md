# Project Architecture

Events API is a Go REST service for creating events, authenticating users, and managing event registrations. It uses Gin for HTTP routing, SQLite for persistence, and JWT for protected routes.

## High-level flow

```text
Client (Postman / curl)
        │
        ▼
   Gin HTTP server (:8080)
        │
        ├── Public routes
        │     /signup, /login
        │     GET /events, GET /events/:id
        │
        └── Authenticated routes (JWT middleware)
              POST/PUT/DELETE /events...
              POST/DELETE /events/:id/register
        │
        ▼
   Handlers (routes/)
        │
        ▼
   Models (models/)  ──►  SQLite (db/ → events.db)
        │
        └── Utils (hash, JWT)
```

## Package layout

| Package | Role |
|---------|------|
| `main.go` | Loads `.env`, opens DB, starts Gin, registers routes |
| `db/` | SQLite connection and schema creation |
| `routes/` | HTTP handlers and route registration |
| `models/` | Domain types and SQL for users, events, registrations |
| `middleware/` | Auth middleware (`Authenticate`) |
| `utils/` | Password hashing (bcrypt) and JWT create/verify |

## Request lifecycle

1. **Startup** — `godotenv.Load()` → `db.InitDB()` → create tables if missing → `routes.RegisterRoutes()` → listen on `:8080`.
2. **Public request** — Gin matches the route and calls the handler; handler uses models to read/write SQLite.
3. **Protected request** — `middleware.Authenticate` reads `Authorization: Bearer <token>`, verifies JWT, stores `userID` on the Gin context, then the handler runs.
4. **Ownership checks** — Update/delete event handlers compare `event.UserID` with the authenticated `userID`.

## Auth

- **Signup** — Hash password with bcrypt, insert into `users`.
- **Login** — Validate email/password, return JWT signed with `JWT_SECRET` (HS256, ~2h expiry).
- **Protected routes** — Require valid Bearer token; `userID` comes from the `user_id` claim.

## Data model

```text
users
  id (PK)
  email (UNIQUE)
  password (hashed)

events
  id (PK)
  name, description, dateTime, location
  userId (FK → users.id)   # event owner

registrations
  id (PK)
  eventId (FK → events.id)
  userId (FK → users.id)
```

## API surface

### Public

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/signup` | Create user |
| `POST` | `/login` | Login, get JWT |
| `GET` | `/events` | List events |
| `GET` | `/events/:id` | Get one event |

### Authenticated

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/events` | Create event (owner = current user) |
| `PUT` | `/events/:id` | Update event (owner only) |
| `DELETE` | `/events/:id` | Delete event (owner only) |
| `POST` | `/events/:id/register` | Register for event |
| `DELETE` | `/events/:id/register` | Cancel registration |

## Key dependencies

- **Gin** — HTTP framework
- **modernc.org/sqlite** — Pure-Go SQLite driver (no CGO)
- **golang-jwt/jwt** — Token signing and verification
- **golang.org/x/crypto/bcrypt** — Password hashing
- **joho/godotenv** — Load `.env` into the process environment

## Configuration

| Variable | Purpose |
|----------|---------|
| `JWT_SECRET` | Secret used to sign/verify JWTs |

See `.env.example` for a template. Copy it to `.env` for local development (`.env` is gitignored).

## Design notes

- Handlers stay thin: bind input, authorize, call model methods, return JSON.
- Models own SQL (`Prepare` / `Exec` / `Query`) against the shared `db.DB` pool.
- The DB connection stays open for the process lifetime; do not close it per request.
- SQLite foreign keys are declared in schema; ensure app logic also enforces ownership and uniqueness where needed (e.g. duplicate registrations).
