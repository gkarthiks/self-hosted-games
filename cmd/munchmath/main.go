package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/stdlib"

	"github.com/gkarthiks/self-hosted-games/internal/games/munchmath"
	"github.com/gkarthiks/self-hosted-games/internal/platform/auth"
	"github.com/gkarthiks/self-hosted-games/internal/platform/db"
	"github.com/gkarthiks/self-hosted-games/internal/platform/profiles"
	"github.com/gkarthiks/self-hosted-games/migrations"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	port := envOr("PORT", "8080")
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}
	sessionSecret := envOr("SESSION_SECRET", "dev-only-change-in-k8s-secret")
	secureCookie := envOr("COOKIE_SECURE", "true") == "true"
	staticDir := envOr("STATIC_DIR", "./web/munchmath/dist")

	pool, err := db.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("database connect failed: %v", err)
	}
	defer pool.Close()

	if err := db.RunMigrations(ctx, pool, migrations.FS); err != nil {
		log.Fatalf("migrations failed: %v", err)
	}

	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()

	store := munchmath.NewStore(sqlDB)
	if err := store.Migrate(ctx); err != nil {
		log.Fatalf("migrate munchmath schema: %v", err)
	}

	authMgr := auth.NewManager(sessionSecret, secureCookie)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	profiles.NewHandler(pool, authMgr).RegisterRoutes(mux)
	munchmath.NewHandler(store, authMgr).RegisterRoutes(mux)

	// Serve React SPA under /munchmath/ with fallback to index.html for client-side routes.
	mux.HandleFunc("GET /munchmath", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/munchmath/", http.StatusMovedPermanently)
	})
	mux.Handle("/munchmath/", http.StripPrefix("/munchmath", spaHandler(staticDir)))

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("munchmath listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}

func spaHandler(dir string) http.Handler {
	fs := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := filepath.Join(dir, filepath.Clean(r.URL.Path))
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			fs.ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(dir, "index.html"))
	})
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
