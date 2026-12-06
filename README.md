# URL Shortener

A small, self-hosted URL shortener built with **Go**, **SQLite** and **React**.
The React frontend is embedded into the Go binary, so the whole app ships as a
single executable (or a single small Docker image).

## Features

- Shorten any `http`/`https` link to a 6-character code
- Redirect (`302`) and count every click atomically
- Per-link stats: click count, created time, last click time
- URL validation: blocks `javascript:`/`ftp:` schemes, links without a host,
  `user@host` phishing tricks and links that point back to the shortener itself
- SQLite storage with simple versioned migrations
- Graceful shutdown on `Ctrl+C` / `SIGTERM`
- No CGO: uses the pure-Go SQLite driver `modernc.org/sqlite`

## Tech stack

| Part     | Tech                                                         |
| -------- | ------------------------------------------------------------ |
| Backend  | Go 1.27 standard library (`net/http`, `database/sql`, `embed`) |
| Database | SQLite (WAL mode) via `modernc.org/sqlite`                   |
| Frontend | React 19, TypeScript, Vite                                   |
| Deploy   | Multi-stage Dockerfile, distroless runtime image             |

## Project structure

```
.
├── main.go            # HTTP handlers, routing, server startup and shutdown
├── store.go           # SQLite access: migrations, save, resolve, stats
├── validate.go        # URL validation
├── validate_test.go   # Table-driven tests for validation
├── config.go          # Configuration from environment variables
├── static.go          # Serves the embedded React build (web/dist)
├── web/               # React + Vite frontend
├── Dockerfile
└── docker-compose.yml
```

## Requirements

- Go 1.27+
- Node.js 24+ (only needed to build the frontend)
- Docker (optional)

## Getting started

### Run with Docker

```bash
docker compose up --build
```

Open <http://localhost:8080>. Data is stored in the `data` Docker volume, so it
survives restarts. `docker compose down -v` deletes it.

### Run as a single binary

The Go binary embeds `web/dist`, so build the frontend first:

```bash
cd web
npm ci
npm run build
cd ..

go build -o server .
./server
```

Open <http://localhost:8080>.

> `go run`, `go build` and `go test` fail with
> `pattern all:web/dist: no matching files found` until the frontend has been
> built at least once.

### Development

Run the backend and the Vite dev server in two terminals:

```bash
# Terminal 1: API on :8080
go run .

# Terminal 2: frontend with hot reload on :5173
cd web
npm run dev
```

Open <http://localhost:5173>. Vite proxies `/api/*` to the Go server, so no
CORS setup is needed.

## Configuration

All settings come from environment variables:

| Variable   | Default                 | Description                                                    |
| ---------- | ----------------------- | -------------------------------------------------------------- |
| `PORT`     | `8080`                  | Port the server listens on                                     |
| `BASE_URL` | `http://localhost:8080` | Public URL used to build short links, e.g. `https://sho.rt`    |
| `DB_PATH`  | `links.db`              | Path to the SQLite database file (`/data/links.db` in Docker)  |

The server refuses to start if `BASE_URL` is not a valid `http`/`https` URL.

## API

All API responses are JSON. Errors have the shape `{"error": "message"}`.

### Create a short link

```http
POST /api/shorten
Content-Type: application/json

{"url": "https://go.dev/doc/"}
```

`201 Created`

```json
{ "code": "aB3xYz", "short_url": "http://localhost:8080/aB3xYz" }
```

`400 Bad Request` for invalid JSON or an invalid URL.

### Get link stats

```http
GET /api/links/{code}
```

`200 OK`

```json
{
  "code": "aB3xYz",
  "target": "https://go.dev/doc/",
  "clicks": 42,
  "created_at": "2026-12-06T12:00:00Z",
  "last_clicked_at": "2026-12-06T15:30:00Z",
  "short_url": "http://localhost:8080/aB3xYz"
}
```

`last_clicked_at` is `null` until the first click. `404 Not Found` if the code
does not exist. Reading stats does not count as a click.

### Follow a short link

```http
GET /{code}
```

`302 Found` with a `Location` header pointing to the original URL, and the
click counter goes up by one. A `302` (not `301`) is used on purpose: browsers
cache `301` redirects and would skip the server, so later clicks would not be
counted.

### Example with curl

```bash
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://go.dev/doc/"}'

curl -i http://localhost:8080/aB3xYz
curl http://localhost:8080/api/links/aB3xYz
```

## Testing

```bash
go vet ./...
go test ./...

cd web
npm run lint
npm run build
```

## Notes

- The frontend has no accounts. The "My links" list is kept in the browser's
  `localStorage` (codes only); stats always come from the server.
- Database migrations run automatically on startup and are tracked with
  SQLite's `PRAGMA user_version`. Add new migrations to the end of the list in
  `store.go`; never edit an existing one.
