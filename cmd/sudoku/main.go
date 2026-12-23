package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gkarthiks/self-hosted-games/internal/games/sudoku"
	"github.com/gkarthiks/self-hosted-games/internal/platform/auth"
	"github.com/gkarthiks/self-hosted-games/internal/platform/db"
	"github.com/gkarthiks/self-hosted-games/internal/platform/profiles"
	"github.com/gkarthiks/self-hosted-games/migrations"
)

//go:embed all:dist
var webDistFS embed.FS

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	databaseURL := envOr("DATABASE_URL", "postgres://sudoku:sudoku@localhost:5432/sudoku?sslmode=disable")
	sessionSecret := envOr("SESSION_SECRET", "dev-only-change-in-k8s-secret")
	listenAddr := envOr("LISTEN_ADDR", ":8080")
	secureCookie := envOr("COOKIE_SECURE", "true") == "true"
	n8nWebhookURL := os.Getenv("N8N_WEBHOOK_URL")

	pool, err := db.Connect(ctx, databaseURL)
	if err != nil {
		log.Fatalf("database connect failed: %v", err)
	}
	defer pool.Close()

	if err := db.RunMigrations(ctx, pool, migrations.FS); err != nil {
		log.Fatalf("migrations failed: %v", err)
	}

	authMgr := auth.NewManager(sessionSecret, secureCookie)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	profiles.NewHandler(pool, authMgr).RegisterRoutes(mux)
	sudoku.NewHandler(pool, authMgr, n8nWebhookURL).RegisterRoutes(mux)

	// Serve embedded React SPA under /sudoku/ with fallback to index.html for client-side routes.
	distSub, err := fs.Sub(webDistFS, "dist")
	if err == nil {
		fileServer := http.FileServer(http.FS(distSub))
		spa := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path := strings.TrimPrefix(r.URL.Path, "/")
			if path == "" {
				path = "index.html"
			}
			if _, err := fs.Stat(distSub, path); err != nil {
				r.URL.Path = "/"
			}
			fileServer.ServeHTTP(w, r)
		})

		mux.HandleFunc("GET /sudoku", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/sudoku/", http.StatusMovedPermanently)
		})
		mux.Handle("/sudoku/", http.StripPrefix("/sudoku", spa))
	}

	srv := &http.Server{
		Addr:              listenAddr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("Sudoku server listening on %s", listenAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
