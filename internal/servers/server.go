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

	"github.com/hellodhlyn/ato/internal/servers/handlers"
	"github.com/jackc/pgx/v5"
)

type Server struct {
	httpServer *http.Server
	dbConn     *pgx.Conn
	logger     *slog.Logger
}

func NewServer(port int) (*Server, error) {
	// Connect to DB
	conn, err := pgx.Connect(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}

	// Set the logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	// Create HTTP server
	mux := http.NewServeMux()
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("pong"))
	})

	mux.Handle("/", ClientHandler())
	mux.Handle("/api/owntrack", handlers.NewOwnTrackHandler(conn, logger))
	mux.Handle("/api/points", handlers.NewPointsHandler(conn, logger))
	mux.Handle("/api/configs", handlers.NewConfigsHandler())

	// Wrap the mux with the logging and CORS middleware
	handler := loggingMiddleware(logger, mux)
	if os.Getenv("ATO_ENV") == "development" {
		handler = corsMiddleware(handler)
	}

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: handler,
	}

	return &Server{dbConn: conn, httpServer: server, logger: logger}, nil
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
