package main

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/lennonkp/api-docuform/internal/application/service"
	"github.com/lennonkp/api-docuform/internal/infra/access"
	"github.com/lennonkp/api-docuform/internal/infra/controller"
	authMiddleware "github.com/lennonkp/api-docuform/internal/infra/middleware"
	"github.com/lennonkp/api-docuform/internal/infra/persistence/postgres"
	"github.com/lennonkp/api-docuform/internal/infra/provider"
)

func main() {
	_ = godotenv.Load()
	production := os.Getenv("GO_ENV") == "production"

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		if production {
			log.Fatal("DATABASE_URL is required in production")
		}
		dbUser := getEnv("DB_USER", "admin")
		dbPassword := getEnv("DB_PASSWORD", "admin")
		dbURL = fmt.Sprintf("postgres://%s:%s@localhost:5432/docuform?sslmode=disable", dbUser, dbPassword)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if len([]byte(jwtSecret)) < 32 {
		log.Fatal("JWT_SECRET must contain at least 32 bytes")
	}

	poolConfig, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		log.Fatalf("invalid DATABASE_URL: %v", err)
	}
	poolConfig.MaxConns = int32(getEnvInt("DB_MAX_CONNS", 5))
	conn, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		log.Fatalf("create database pool: %v", err)
	}
	defer conn.Close()

	startupCtx, startupCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer startupCancel()
	if err := conn.Ping(startupCtx); err != nil {
		log.Fatalf("connect to database: %v", err)
	}

	jwtProvider := provider.NewJWTProvider(provider.JWTConfig{
		SecretKey:     jwtSecret,
		TokenDuration: 24 * time.Hour,
	})

	userRepo := postgres.NewUserRepository(conn)
	templateRepo := postgres.NewTemplateRepository(conn)
	userService := service.NewUserService(userRepo)
	templateService := service.NewTemplateService(templateRepo)
	sessions := &provider.SessionProvider{JWT: jwtProvider, Pool: conn}
	accessStore := &access.Store{Pool: conn}
	accounts := &access.Accounts{Store: accessStore, Users: userService}
	authService := service.NewAuthService(userService, sessions)
	authMw := authMiddleware.NewAuthMiddleware(sessions)
	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" && !production {
		frontendURL = "http://localhost:3000"
	}
	allowedOrigins := splitNonEmpty(frontendURL)
	authController := controller.NewAuthController(authService, jwtProvider.TokenDuration())
	templateController := controller.NewTemplateController(templateService)

	r := chi.NewRouter()
	r.Use(access.SecurityHeaders)
	r.Use(access.SameOrigin)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(120 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := conn.Ping(ctx); err != nil {
			http.Error(w, `{"status":"not_ready"}`, http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ready"}`))
	})

	apiRouter := chi.NewRouter()
	apiRouter.Use(middleware.SetHeader("Content-Type", "application/json"))
	apiRouter.Get("/public/config", authController.PublicConfig)
	apiRouter.Post("/auth", accounts.Signup)
	apiRouter.Route("/auth", func(r chi.Router) {
		r.Post("/", accounts.Signup)
		r.With(accessStore.LimitLogin).Post("/login", authController.Signin)
		r.Get("/recovery-config", accounts.RecoveryConfig)
		r.Post("/recover", accounts.Recover)
		r.Post("/access", accounts.Accept)
		r.Post("/logout", authController.Logout)
		r.Get("/me", authController.Me)
	})
	apiRouter.Route("/templates", func(r chi.Router) {
		r.Use(authMw.RequireAuth)
		r.Use(accessStore.RequireWrite)
		r.Post("/", templateController.CreateTemplate)
		r.Get("/", templateController.FindAll)
		r.Get("/{id}", templateController.FindById)
		r.Put("/{id}", templateController.UpdateTemplate)
		r.Delete("/{id}", templateController.DeleteTemplate)
	})

	gotenbergURL := getEnv("GOTENBERG_URL", "http://localhost:3030")
	gotenbergAudience := os.Getenv("GOTENBERG_AUDIENCE")
	if production && (os.Getenv("GOTENBERG_URL") == "" || gotenbergAudience == "") {
		log.Fatal("GOTENBERG_URL and GOTENBERG_AUDIENCE are required in production")
	}
	documentController := controller.NewDocumentController(provider.NewGotenbergProvider(gotenbergURL, gotenbergAudience), accessStore)
	apiRouter.Route("/documents", func(r chi.Router) {
		r.Use(authMw.RequireAuth)
		r.Post("/generate/gotenberg", documentController.GeneratePDF)
	})
	apiRouter.With(authMw.RequireAuth).Get("/account/access", accessStore.Account)
	apiRouter.With(authMw.RequireAuth).Post("/account/password", accounts.ChangePassword)
	r.Mount("/api", apiRouter)

	webDir := os.Getenv("WEB_DIR")
	if webDir != "" {
		if _, err := os.Stat(filepath.Join(webDir, "index.html")); err != nil {
			log.Fatalf("WEB_DIR has no index.html: %v", err)
		}
		r.NotFound(spaHandler(webDir).ServeHTTP)
	}

	port := getEnv("PORT", "3333")
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		log.Printf("Docuform listening on port %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("HTTP server shutdown: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil || value < 1 {
		return defaultValue
	}
	return value
}

func splitNonEmpty(value string) []string {
	var values []string
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			values = append(values, item)
		}
	}
	return values
}

func spaHandler(webDir string) http.Handler {
	webFS := os.DirFS(webDir)
	files := http.FileServer(http.FS(webFS))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name != "." && fs.ValidPath(name) {
			if info, err := fs.Stat(webFS, name); err == nil && !info.IsDir() {
				files.ServeHTTP(w, r)
				return
			}
			if path.Ext(name) != "" {
				http.NotFound(w, r)
				return
			}
		}
		http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
	})
}
