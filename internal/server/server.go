package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	swagger "github.com/swaggo/http-swagger"

	"github.com/gv1don/subscriptions-service/internal/config"
	"github.com/gv1don/subscriptions-service/internal/handler"
	"github.com/gv1don/subscriptions-service/internal/middleware"
	"github.com/gv1don/subscriptions-service/internal/repository"
)

type Server struct {
	cfg    *config.Config
	log    *slog.Logger
	pool   *pgxpool.Pool
	router *chi.Mux
	http   *http.Server
}

func New(cfg *config.Config, log *slog.Logger, pool *pgxpool.Pool) *Server {
	return &Server{
		cfg:  cfg,
		log:  log,
		pool: pool,
	}
}

func (s *Server) Start(ctx context.Context) error {
	s.initRouter()

	s.http = &http.Server{
		Addr:         fmt.Sprintf(":%s", s.cfg.ServerPort),
		Handler:      s.router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		s.log.Info("starting server", "port", s.cfg.ServerPort)
		if err := s.http.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.log.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	s.log.Info("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return s.http.Shutdown(shutdownCtx)
}

func (s *Server) initRouter() {
	s.router = chi.NewRouter()

	s.router.Use(chimiddleware.RequestID)
	s.router.Use(chimiddleware.RealIP)
	s.router.Use(middleware.Logger(s.log))
	s.router.Use(chimiddleware.Recoverer)

	subRepo := repository.NewSubscription(s.pool)
	subHandler := handler.NewSubscription(subRepo, s.log)

	s.router.Route("/api/v1/subscriptions", func(r chi.Router) {
		r.Post("/", subHandler.Create)
		r.Get("/", subHandler.List)
		r.Get("/total-cost", subHandler.GetTotalCost)
		r.Get("/{id}", subHandler.GetByID)
		r.Patch("/{id}", subHandler.Update)
		r.Delete("/{id}", subHandler.Delete)
	})

	s.router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger/", http.StatusFound)
	})

	s.router.Get("/swagger", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger/", http.StatusMovedPermanently)
	})

	s.router.Get("/swagger/doc.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, swaggerDocPath())
	})
	s.router.Get("/swagger/*", swagger.Handler(
		swagger.URL("/swagger/doc.json"),
	))

	s.router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})
}

func swaggerDocPath() string {
	if p := os.Getenv("SWAGGER_DOC_PATH"); p != "" {
		return p
	}
	return filepath.Join("docs", "swagger.json")
}
