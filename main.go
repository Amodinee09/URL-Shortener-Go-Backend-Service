// =====================================================================
//  URL Shortener — a small backend web service written in Go
// =====================================================================
//
//  This is an HTTP server that shortens long URLs (like bit.ly).
//
//  It exposes two endpoints:
//
//    1. POST /shorten
//         Body (JSON): { "url": "https://some/very/long/link" }
//         Returns    : { "short_url": "http://localhost:8080/abc123" }
//
//    2. GET /{code}
//         Visiting the short link (e.g. /abc123) redirects the
//         browser to the original long URL.
//
//  How it works internally:
//    - We keep a map of  code -> original URL  (in memory).
//    - On POST /shorten we generate a random short code, store the
//      mapping, and return the short URL.
//    - On GET /{code} we look up the code and send an HTTP redirect.
//
//  Run:
//     go run main.go
//  Then in another terminal:
//     curl -X POST localhost:8080/shorten -d "{\"url\":\"https://go.dev\"}"
//
// =====================================================================

package main

import (
	"encoding/json" // to read/write JSON
	"fmt"
	"math/rand" // to generate random short codes
	"net/http"  // Go's built-in HTTP server
	"sync"      // to safely share the map across requests
)

// ---------------------------------------------------------------------
//  Storage
// ---------------------------------------------------------------------
//
//  We store the mapping  shortCode -> originalURL  in a normal map.
//
//  A web server handles many requests at the same time (concurrently),
//  and multiple requests could touch the map at once. A plain map is
//  NOT safe for that, so we guard it with a mutex (a lock): only one
//  goroutine can modify the map at a time.
// ---------------------------------------------------------------------

type Store struct {
	mu   sync.Mutex        // the lock
	urls map[string]string // code -> original URL
}

// create a new, empty store
func NewStore() *Store {
	return &Store{
		urls: make(map[string]string),
	}
}

// save a (code -> url) mapping
func (s *Store) Save(code, url string) {
	s.mu.Lock()         // take the lock
	defer s.mu.Unlock() // release it when this function returns
	s.urls[code] = url
}

// look up a code; returns the url and whether it was found
func (s *Store) Get(code string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	url, found := s.urls[code]
	return url, found
}

// ---------------------------------------------------------------------
//  Short-code generator
// ---------------------------------------------------------------------
//
//  We build a random 6-character code from letters and digits,
//  e.g. "aZ3kP9".
// ---------------------------------------------------------------------

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generateCode(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// ---------------------------------------------------------------------
//  The server ties the store and the HTTP handlers together
// ---------------------------------------------------------------------

type Server struct {
	store *Store
}

// The JSON shapes for the /shorten request and response.
type shortenRequest struct {
	URL string `json:"url"`
}
type shortenResponse struct {
	ShortURL string `json:"short_url"`
}

// ------- Handler 1: POST /shorten -------
//
//  Reads a JSON body with a long URL, makes a short code, stores it,
//  and returns the short URL as JSON.
func (srv *Server) handleShorten(w http.ResponseWriter, r *http.Request) {
	// only allow POST here
	if r.Method != http.MethodPost {
		http.Error(w, "Use POST", http.StatusMethodNotAllowed)
		return
	}

	// decode the JSON body into our struct
	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
		http.Error(w, "Invalid JSON or missing 'url'", http.StatusBadRequest)
		return
	}

	// make a unique short code (retry if it happens to collide)
	code := generateCode(6)
	for {
		if _, exists := srv.store.Get(code); !exists {
			break
		}
		code = generateCode(6)
	}

	// store the mapping
	srv.store.Save(code, req.URL)

	// build the full short URL and return it as JSON
	shortURL := fmt.Sprintf("http://localhost:8080/%s", code)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(shortenResponse{ShortURL: shortURL})

	fmt.Printf("Shortened %s -> %s\n", req.URL, shortURL)
}

// ------- Handler 2: GET /{code} -------
//
//  Looks up the code from the path and redirects to the original URL.
func (srv *Server) handleRedirect(w http.ResponseWriter, r *http.Request) {
	// the path looks like "/abc123" -> strip the leading "/"
	code := r.URL.Path[1:]

	// empty path -> just a friendly message
	if code == "" {
		fmt.Fprintln(w, "URL Shortener is running. POST a URL to /shorten")
		return
	}

	// look up the code
	url, found := srv.store.Get(code)
	if !found {
		http.Error(w, "Short URL not found", http.StatusNotFound)
		return
	}

	// send an HTTP redirect to the original URL
	http.Redirect(w, r, url, http.StatusFound)
}

// ---------------------------------------------------------------------
//  main — wire up routes and start the server
// ---------------------------------------------------------------------

func main() {
	srv := &Server{store: NewStore()}

	// route requests: /shorten goes to the shorten handler,
	// everything else ("/", "/abc123", ...) goes to the redirect handler
	http.HandleFunc("/shorten", srv.handleShorten)
	http.HandleFunc("/", srv.handleRedirect)

	fmt.Println("Server running on http://localhost:8080")
	// start listening; this blocks forever (until you stop it)
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Server error:", err)
	}
}
