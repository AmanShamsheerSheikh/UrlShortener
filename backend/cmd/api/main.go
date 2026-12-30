package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AmanShamsheerSheikh/UrlShortener/internal/auth"
	"github.com/AmanShamsheerSheikh/UrlShortener/internal/database"
	"github.com/AmanShamsheerSheikh/UrlShortener/internal/middleware"
	"github.com/AmanShamsheerSheikh/UrlShortener/internal/url"
	"github.com/AmanShamsheerSheikh/UrlShortener/internal/user"
)

func main() {
	dbCtx := context.Background()

	pool, err := database.CreatePostgresPool(dbCtx)

	if err != nil {
		slog.Error("Error connecting to database", "error", err)
		os.Exit(1)
	}

	defer pool.Close()

	fmt.Println("Connected to pool!")

	secret, exists := os.LookupEnv("JWT_SECRET")
	if !exists || secret == "" {
		slog.Error("JWT secret not found")
		os.Exit(1)
	}

	jwtService := auth.NewJWTService([]byte(secret), "url-shortener")

	userRepo := user.NewPostgresRepository(pool)
	userServicer := user.NewService(userRepo, jwtService)
	userHandler := user.NewHandler(userServicer)

	urlRepo := url.NewPostgresRepository(pool)
	urlService := url.NewService(urlRepo)
	urlHandler := url.NewHandler(urlService)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{shortCode}", urlHandler.FetchLongUrl)

	mux.HandleFunc("POST /auth/register", userHandler.Register)

	mux.HandleFunc("POST /auth/login", userHandler.Login)

	mux.HandleFunc("POST /auth/refresh", userHandler.RefreshAuthToken)

	mux.HandleFunc("POST /auth/logout", userHandler.Logout)

	mux.Handle("POST /api/urls",
		middleware.LoginMiddleware(http.HandlerFunc(urlHandler.CreateShortUrl), jwtService),
	)

	mux.Handle("GET /api/urls",
		middleware.LoginMiddleware(http.HandlerFunc(urlHandler.GetUrls), jwtService),
	)

	mux.Handle("POST /api/delete",
		middleware.LoginMiddleware(http.HandlerFunc(urlHandler.DeleteUrl), jwtService),
	)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	serverCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-serverCtx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown error", "err", err)
	}
}
