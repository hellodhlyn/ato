package servers

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hellodhlyn/ato/internal/servers/handlers/auth"
	"github.com/hellodhlyn/ato/internal/servers/handlers/collects"
	"github.com/hellodhlyn/ato/internal/servers/handlers/configs"
	"github.com/hellodhlyn/ato/internal/servers/handlers/points"
	"github.com/hellodhlyn/ato/internal/servers/middlewares"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	httpServer *http.Server
	logger     *slog.Logger
}

func NewServer(port int) (*Server, error) {
	// Connect to DB
	pool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}

	// Set the logger
	logLevel := slog.LevelInfo
	if os.Getenv("ATO_ENV") == "development" {
		logLevel = slog.LevelDebug
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel}))

	// Create HTTP server
	mux := http.NewServeMux()
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("pong"))
	})

	// ========= Handlers =========
	// Wrap the mux with the logging and CORS middleware
	handler := middlewares.Logging(logger, mux)
	if os.Getenv("ATO_ENV") == "development" {
		handler = middlewares.CORS(handler)
	}

	// Handle client requests
	mux.Handle("/", ClientHandler())

	// Handle authorization requests
	authHandler, err := auth.NewWebAuthnHandler(pool, logger)
	if err != nil {
		return nil, err
	}
	mux.Handle("/auth/", authHandler)

	// Handle client API requests
	mux.Handle("/api/points", middlewares.AuthenticateUser(points.NewHandler(pool, logger), logger))
	mux.Handle("/api/configs", middlewares.AuthenticateUser(configs.NewHandler(), logger))

	// Handle collection API requests
	mux.Handle("/collect/owntracks", middlewares.BasicAuthAPI(collects.NewOwnTrackHandler(pool, logger), logger, pool, "collect:owntracks"))

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: handler,
	}

	return &Server{httpServer: server, logger: logger}, nil
}

func (s *Server) Listen() error {
	// Start the server
	serverErrors := make(chan error, 1)
	go func() {
		s.logger.Info("Server listening", "addr", s.httpServer.Addr)
		serverErrors <- s.httpServer.ListenAndServe()
	}()

	// Handle shutdown signals
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)
	select {
	case err := <-serverErrors:
		if err != nil && err != http.ErrServerClosed {
			s.logger.Error("Server error", "error", err)
		}
	case <-shutdown:
		s.logger.Info("Shutting down...")
	}

	// Gracefully shutdown the server
	return s.Shutdown()
}

func (s *Server) Shutdown() error {
	// Create shutdown context with 30 second timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return s.httpServer.Shutdown(ctx)
}
