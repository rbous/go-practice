package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	_ "modernc.org/sqlite"
)

const BASE_URL = "localhost"
const PORT = ":3333"

type Server struct {
	db *sql.DB
}

type Body struct {
	Endpoint    string `json:"endpoint"`
	RedirectURL string `json:"url"`
}

func initDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	const schema = `
	CREATE TABLE IF NOT EXISTS links (
		endpoint TEXT PRIMARY KEY,
		url TEXT NOT NULL
	);`

	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	var body = Body{}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json body.", http.StatusBadRequest)
		return
	}

	if body.Endpoint == "" || body.RedirectURL == "" {
		http.Error(w, "endpoint and url are required.", http.StatusBadRequest)
		return
	}

	_, err := s.db.Exec(
		`INSERT INTO links(endpoint, url) VALUES(?, ?) ON CONFLICT(endpoint) DO UPDATE SET url = excluded.url`,
		body.Endpoint,
		body.RedirectURL,
	)
	if err != nil {
		http.Error(w, "failed to save endpoint.", http.StatusInternalServerError)
		return
	}

	w.Write([]byte("added endpoint: /" + body.Endpoint + "\n"))
	fmt.Printf("\nadded '/%s' mapping to '%s'\n", body.Endpoint, body.RedirectURL)
}

func (s *Server) redirect(w http.ResponseWriter, r *http.Request) {
	endpoint := chi.URLParam(r, "endpoint")

	var url string
	err := s.db.QueryRow(`SELECT url FROM links WHERE endpoint = ?`, endpoint).Scan(&url)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "endpoint is not saved as a redirect.", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "failed to fetch endpoint.", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, url, http.StatusFound)
	fmt.Printf("\nredirected '%s' to '%s'\n", endpoint, url)
}

func (s *Server) remove(w http.ResponseWriter, r *http.Request) {
	var body = Body{}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json body.", http.StatusBadRequest)
		return
	}
	if body.Endpoint == "" {
		http.Error(w, "endpoint is required.", http.StatusBadRequest)
		return
	}

	res, err := s.db.Exec(`DELETE FROM links WHERE endpoint = ?`, body.Endpoint)
	if err != nil {
		http.Error(w, "failed to delete endpoint.", http.StatusInternalServerError)
		return
	}

	rows, err := res.RowsAffected()
	if err != nil {
		http.Error(w, "failed to delete endpoint.", http.StatusInternalServerError)
		return
	}

	if rows == 0 {
		http.Error(w, "endpoint does not exist.", http.StatusNotFound)
		return
	}

	w.Write([]byte("deleted endpoint.\n"))
	fmt.Printf("\nremoved %s mapping\n", body.Endpoint)
}

func handler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("root.\n"))
}

func main() {
	db, err := initDB("shortener.db")
	if err != nil {
		log.Fatalf("failed to initialize db: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(
		`INSERT INTO links(endpoint, url) VALUES('test', 'https://tesla.com') ON CONFLICT(endpoint) DO UPDATE SET url = excluded.url`,
	); err != nil {
		log.Fatalf("failed to seed test endpoint: %v", err)
	}

	if _, err := db.Exec(
		`INSERT INTO links(endpoint, url) VALUES('google', 'https://google.com') ON CONFLICT(endpoint) DO UPDATE SET url = excluded.url`,
	); err != nil {
		log.Fatalf("failed to seed google endpoint: %v", err)
	}

	srv := &Server{db: db}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/", handler)
	r.Post("/", srv.create)
	r.Delete("/", srv.remove)
	r.Get("/{endpoint}", srv.redirect)

	fmt.Printf("listening on %s\n", PORT)
	if err := http.ListenAndServe(BASE_URL+PORT, r); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
