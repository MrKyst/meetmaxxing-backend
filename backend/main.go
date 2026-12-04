package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"meetplanner/internal/config"
	"meetplanner/internal/handler"
	"meetplanner/internal/repository"
	"meetplanner/internal/service"
	"meetplanner/pkg/database"
	"meetplanner/pkg/middleware"
)

func main() {
	cfg := config.Load()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	users := repository.NewUserRepository(pool)
	meets := repository.NewMeetRepository(pool)
	authService := service.NewAuthService(users, cfg.JWTSecret, cfg.JWTTTL)
	meetService := service.NewMeetService(meets)
	authHandler := handler.NewAuthHandler(authService)
	meetHandler := handler.NewMeetHandler(meetService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	auth := middleware.JWT(cfg.JWTSecret)
	mux.Handle("GET /api/v1/me", auth(http.HandlerFunc(authHandler.Me)))
	mux.Handle("POST /api/v1/meetings", auth(http.HandlerFunc(meetHandler.Create)))
	mux.Handle("GET /api/v1/meetings", auth(http.HandlerFunc(meetHandler.List)))
	mux.Handle("GET /api/v1/meetings/{id}", auth(http.HandlerFunc(meetHandler.Get)))
	mux.Handle("PATCH /api/v1/meetings/{id}", auth(http.HandlerFunc(meetHandler.Update)))
	mux.Handle("DELETE /api/v1/meetings/{id}", auth(http.HandlerFunc(meetHandler.Delete)))
	mux.Handle("POST /api/v1/meetings/{id}/votes", auth(http.HandlerFunc(meetHandler.Vote)))
	mux.Handle("POST /api/v1/meetings/{id}/finalize", auth(http.HandlerFunc(meetHandler.Finalize)))

	addr := cfg.Addr
	log.Printf("API listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, securityHeaders(cors(cfg.CORSOrigin, mux))))
}

func cors(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
		w.Header().Set("Vary", "Origin")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

var _ = os.Getenv
