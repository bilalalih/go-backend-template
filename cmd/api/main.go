package main

import (
	"net/http"

	"github.com/bilalalih/go-backend-template/internal/config"
	"github.com/bilalalih/go-backend-template/internal/handlers"
	"github.com/bilalalih/go-backend-template/internal/httpserver"
)

func main() {
	cfg := config.Load()

	mux := http.NewServeMux()
	mux.HandleFunc("/health", handlers.Health)
	mux.Handle("/v1/auth/login", handlers.Login(cfg.JWTSecret))

	protected := http.NewServeMux()
	protected.HandleFunc("/v1/me", handlers.Me)

	// middleware chain
	handler := httpserver.RequestID(mux)

	// mount protected with auth
	mux.Handle("/v1/me", httpserver.Auth(cfg.JWTSecret)(protected))

	srv := httpserver.New(":"+cfg.Port, handler)
	_ = srv.Start()
}
