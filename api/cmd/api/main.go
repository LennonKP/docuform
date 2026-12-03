package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/lennonkp/api-docuform/internal/application/service"
	"github.com/lennonkp/api-docuform/internal/infra/controller"
	authMiddleware "github.com/lennonkp/api-docuform/internal/infra/middleware"
	"github.com/lennonkp/api-docuform/internal/infra/persistence/postgres"
	"github.com/lennonkp/api-docuform/internal/infra/provider"
)

func main() {
	ctx := context.Background()
	_ = godotenv.Load()

	dbUser := getEnv("DB_USER", "admin")
	dbPassword := getEnv("DB_PASSWORD", "admin")
	defaultDBURL := fmt.Sprintf("postgres://%s:%s@localhost:5432/docuform?sslmode=disable", dbUser, dbPassword)

	dbURL := getEnv("DATABASE_URL", defaultDBURL)
	const localJWTSecret = "docuform-development-only-change-before-deploying"
	jwtSecret := getEnv("JWT_SECRET", localJWTSecret)
	if os.Getenv("GO_ENV") == "production" {
		switch strings.TrimSpace(jwtSecret) {
		case "", localJWTSecret, "your-super-secret-key-change-in-production":
			log.Fatal("JWT_SECRET must be configured in production")
		}
	}
	port := getEnv("PORT", "3333")

	fmt.Println("Starting database pool...")
	conn, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	jwtProvider := provider.NewJWTProvider(provider.JWTConfig{
		SecretKey:     jwtSecret,
		TokenDuration: 24 * time.Hour,
	})

	postgresUserRepo := postgres.NewUserRepository(conn)
	postgresTemplateRepo := postgres.NewTemplateRepository(conn)

	userService := service.NewUserService(postgresUserRepo)
	templateService := service.NewTemplateService(postgresTemplateRepo)
	authService := service.NewAuthService(userService, jwtProvider)

	authMw := authMiddleware.NewAuthMiddleware(jwtProvider)

	authController := controller.NewAuthController(authService, jwtProvider.TokenDuration())
	templateController := controller.NewTemplateController(templateService)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))
	r.Use(middleware.SetHeader("Content-Type", "application/json"))

	frontendURL := getEnv("FRONTEND_URL", "http://localhost:3000,https://docuform.lennonporto-ee4.workers.dev")
	allowedOrigins := strings.Split(frontendURL, ",")

	// CORS configuration
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   allowedOrigins,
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
