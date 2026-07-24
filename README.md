# Events API

A REST API for managing events, built with [Gin](https://github.com/gin-gonic/gin) and SQLite (`modernc.org/sqlite`).

## Requirements

- Go 1.23+

## Run

```bash
go run .
```

The server listens on `http://localhost:8080` and creates `events.db` on first start.

## API

| Method   | Path           | Description      |
|----------|----------------|------------------|
| `GET`    | `/events`      | List all events  |
| `GET`    | `/events/:id`  | Get one event    |
| `POST` | `/events`      | Create an event  |
| `PUT`    | `/events/:id`  | Update an event  |
| `DELETE` | `/events/:id`  | Delete an event  |

### Create / update body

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
# Create
curl -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"Meetup\",\"description\":\"Go study group\",\"dateTime\":\"2026-06-12T12:10:55Z\",\"location\":\"Online\"}"

# List
curl http://localhost:8080/events

# Get by id
curl http://localhost:8080/events/1

# Update
curl -X PUT http://localhost:8080/events/1 \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"Meetup\",\"description\":\"Updated\",\"dateTime\":\"2026-06-12T14:00:00Z\",\"location\":\"Online\"}"

# Delete
curl -X DELETE http://localhost:8080/events/1
```

## Project layout

```
.
├── main.go          # App entrypoint
├── db/              # SQLite setup
├── models/          # Event model + DB helpers
└── routes/          # HTTP handlers
```
