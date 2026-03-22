package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lennonkp/api-docuform/internal/application/service"
	"github.com/lennonkp/api-docuform/internal/infra/controller"
	authMiddleware "github.com/lennonkp/api-docuform/internal/infra/middleware"
	"github.com/lennonkp/api-docuform/internal/infra/persistence/postgres"
	"github.com/lennonkp/api-docuform/internal/infra/provider"
)

func main() {
	ctx := context.Background()

	// Configuration (TODO: use environment variables or config file)
	dbURL := getEnv("DATABASE_URL", "postgres://admin:admin@localhost:5432/docuform?sslmode=disable")
	jwtSecret := getEnv("JWT_SECRET", "your-super-secret-key-change-in-production")
	port := getEnv("PORT", "3333")

	fmt.Println("Starting database pool...")
	conn, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	// Initialize providers
	jwtProvider := provider.NewJWTProvider(provider.JWTConfig{
		SecretKey:     jwtSecret,
		TokenDuration: 24 * time.Hour,
	})

	// Initialize repositories
	postgresUserRepo := postgres.NewUserRepository(conn)
	postgresTemplateRepo := postgres.NewTemplateRepository(conn)

	// Initialize services
	userService := service.NewUserService(postgresUserRepo)
	templateService := service.NewTemplateService(postgresTemplateRepo)
	authService := service.NewAuthService(userService, jwtProvider)

	// Initialize middleware
	authMw := authMiddleware.NewAuthMiddleware(jwtProvider)

	// Initialize controllers
	authController := controller.NewAuthController(authService, jwtProvider.TokenDuration())
	templateController := controller.NewTemplateController(templateService)

	// Setup router
	r := chi.NewRouter()

	// Global middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))
	r.Use(middleware.SetHeader("Content-Type", "application/json"))

	// CORS configuration
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Auth routes (public)
	r.Route("/auth", func(r chi.Router) {
		r.Post("/", authController.Signup)
		r.Post("/login", authController.Signin)
		r.Post("/logout", authController.Logout)
		r.Get("/me", authController.Me)
	})

	// Template routes (protected)
	r.Route("/templates", func(r chi.Router) {
		r.Use(authMw.RequireAuth)
		r.Post("/", templateController.CreateTemplate)
		r.Get("/", templateController.FindAll)
		r.Get("/{id}", templateController.FindById)
		r.Put("/{id}", templateController.UpdateTemplate)
	})


	gotenbergURL := getEnv("GOTENBERG_URL", "http://localhost:3030")
	gotenberg := provider.NewGotenbergProvider(gotenbergURL)
	documentController := controller.NewDocumentController(gotenberg)

	r.Route("/documents", func(r chi.Router) {
		r.Use(authMw.RequireAuth)
		r.Post("/generate/gotenberg", documentController.GeneratePDF)
	})

	// Setup server with graceful shutdown
	server := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	// Start server in goroutine
	go func() {
		fmt.Printf("App started on port %s\n", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("Shutting down server...")

	// Give outstanding requests 5 seconds to complete
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	fmt.Println("Server exited properly")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
