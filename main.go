package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type app struct {
	store *Store
	cfg   config
}

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	Code     string `json:"code"`
	ShortURL string `json:"short_url"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("failed to write JSON: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}

func (a *app) shorten(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	target, err := validateURL(req.URL, a.cfg.selfHost)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	code, err := a.store.Save(r.Context(), target)
	if err != nil {
		log.Printf("shorten: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusCreated, shortenResponse{
		Code:     code,
		ShortURL: a.shortURL(code),
	})
}

func (a *app) shortURL(code string) string {
	return fmt.Sprintf("%s/%s", a.cfg.BaseURL, code)
}

type statsResponse struct {
	LinkStats
	ShortURL string `json:"short_url"`
}

func (a *app) stats(w http.ResponseWriter, r *http.Request) {
	st, ok, err := a.store.Stats(r.Context(), r.PathValue("code"))
	if err != nil {
		log.Printf("stats: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "link not found")
		return
	}

	writeJSON(w, http.StatusOK, statsResponse{
		LinkStats: st,
		ShortURL:  a.shortURL(st.Code),
	})
}

func (a *app) redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	target, ok, err := a.store.Resolve(r.Context(), code)
	if err != nil {
		log.Printf("redirect: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	store, err := NewStore(cfg.DBPath)
	if err != nil {
		return err
	}
	defer store.Close()

	a := &app{store: store, cfg: cfg}

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/shorten", a.shorten)
	mux.HandleFunc("GET /api/links/{code}", a.stats)
	mux.HandleFunc("GET /{code}", a.redirect)

	if err := registerStatic(mux); err != nil {
		return fmt.Errorf("failed to load frontend: %w", err)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Printf("Server running: %s (port %s, db %s)", cfg.BaseURL, cfg.Port, cfg.DBPath)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	log.Println("Shutting down... finishing active requests")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}

	log.Println("Server stopped")
	return nil
}
