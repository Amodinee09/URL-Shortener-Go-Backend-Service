# URL Shortener

A small backend web service written in Go that shortens long URLs
(similar to bit.ly / tinyurl). It exposes a REST endpoint to create a
short link and redirects visitors from the short link to the original URL.

## Endpoints

### `POST /shorten`
Send a long URL as JSON, get a short URL back.

Request body:
```json
{ "url": "https://go.dev/doc/effective_go" }
```
Response:
```json
{ "short_url": "http://localhost:8080/aZ3kP9" }
```

### `GET /{code}`
Visiting a short link (e.g. `http://localhost:8080/aZ3kP9`) redirects the
browser to the original long URL.

## Build & run

Requires Go (1.22+). From the project folder:

```bash
go run main.go
```

The server starts on `http://localhost:8080`.

Try it (in a second terminal):

```bash
# create a short URL
curl -X POST localhost:8080/shorten -d '{"url":"https://go.dev"}'
# -> {"short_url":"http://localhost:8080/aZ3kP9"}

# follow the short link (-L follows the redirect)
curl -L localhost:8080/aZ3kP9
```

Or paste the short URL into a browser and it will redirect.

## How it works

```
  POST /shorten {"url": "..."}
        |
        v
  generate a random 6-char code (e.g. aZ3kP9)
        |
        v
  store  code -> original URL  in an in-memory map
        |
        v
  return {"short_url": ".../aZ3kP9"}


  GET /aZ3kP9
        |
        v
  look up "aZ3kP9" in the map
        |
        v
  HTTP 302 redirect to the original URL
```

Key backend concepts demonstrated:
- An HTTP server using Go's standard `net/http`
- Request routing (`/shorten` vs `/{code}`)
- HTTP methods (POST to create, GET to redirect)
- JSON request/response encoding and decoding
- In-memory storage with a `sync.Mutex` for safe concurrent access
- HTTP redirects (302 Found)

## Project structure
- `main.go` — the entire service (storage, code generator, HTTP handlers, main)
- `go.mod` — Go module definition

## Possible extensions
- Persist mappings to a file or database so they survive a restart
- Allow custom short codes (`/shorten` with a chosen alias)
- Track how many times each short link is visited (click counter)
- Add basic URL validation
