# Events API

A REST API for managing events, users, and registrations. Built with [Gin](https://github.com/gin-gonic/gin), SQLite (`modernc.org/sqlite`), JWT auth, and bcrypt password hashing.

## Requirements

- Go 1.23+

## Setup

```powershell
copy .env.example .env
```

Set a real value for `JWT_SECRET` in `.env`, then:

```bash
go run .
```

The server listens on `http://localhost:8080` and creates `events.db` on first start.

## Auth

Protected routes require:

```http
Authorization: Bearer <token>
```

Get a token via `POST /login` after signing up.

## API

### Public

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/signup` | Create a user |
| `POST` | `/login` | Login and receive a JWT |
| `GET` | `/events` | List all events |
| `GET` | `/events/:id` | Get one event |

### Authenticated

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/events` | Create an event (owner = current user) |
| `PUT` | `/events/:id` | Update an event (owner only) |
| `DELETE` | `/events/:id` | Delete an event (owner only) |
| `POST` | `/events/:id/register` | Register for an event |
| `DELETE` | `/events/:id/register` | Cancel registration |

### Request bodies

**Signup / login**

```json
{
  "email": "user@example.com",
  "password": "secret"
}
```

**Create / update event**

```json
{
  "name": "Meetup",
  "description": "Go study group",
  "dateTime": "2026-06-12T12:10:55.002Z",
  "location": "Online"
}
```

`dateTime` accepts RFC3339 (with `Z` or offset) or a local datetime without timezone (e.g. `2026-06-12T12:10:55.002`).

### Examples

```bash
# Signup
curl -X POST http://localhost:8080/signup \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"user@example.com\",\"password\":\"secret\"}"

# Login (save the token from the response)
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"user@example.com\",\"password\":\"secret\"}"

# Create event
curl -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d "{\"name\":\"Meetup\",\"description\":\"Go study group\",\"dateTime\":\"2026-06-12T12:10:55Z\",\"location\":\"Online\"}"

# List events
curl http://localhost:8080/events

# Get by id
curl http://localhost:8080/events/1

# Update event
curl -X PUT http://localhost:8080/events/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d "{\"name\":\"Meetup\",\"description\":\"Updated\",\"dateTime\":\"2026-06-12T14:00:00Z\",\"location\":\"Online\"}"

# Register for event
curl -X POST http://localhost:8080/events/1/register \
  -H "Authorization: Bearer YOUR_TOKEN"

# Cancel registration
curl -X DELETE http://localhost:8080/events/1/register \
  -H "Authorization: Bearer YOUR_TOKEN"

# Delete event
curl -X DELETE http://localhost:8080/events/1 \
  -H "Authorization: Bearer YOUR_TOKEN"
```

## Project layout

```
.
├── main.go              # Entrypoint (loads .env, starts server)
├── db/                  # SQLite connection + schema
├── models/              # User, Event, registration helpers
├── routes/              # HTTP handlers
├── middleware/          # JWT auth middleware
├── utils/               # bcrypt + JWT helpers
├── docs/
│   ├── architecture.md  # Architecture overview
│   └── postman/         # Postman collection
└── .env.example         # Env template
```

## Docs

- Architecture: [`docs/architecture.md`](docs/architecture.md)
- Postman: import [`docs/postman/go-rest-api.json`](docs/postman/go-rest-api.json)
