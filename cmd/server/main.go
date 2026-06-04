package main

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jacoboneill/goto/internal/controllers"
	db "github.com/jacoboneill/goto/internal/db"
	"github.com/jacoboneill/goto/internal/handlers"
	_ "modernc.org/sqlite"
)

func initDatabase() (*db.Queries, error) {
	const dbFP = "/data/main.db"

	conn, err := sql.Open("sqlite", dbFP)
	if err != nil {
		return nil, err
	}

	_, err = conn.ExecContext(context.Background(), db.DDL)
	if err != nil {
		return nil, err
	}

	return db.New(conn), nil
}

func initMux(h *handlers.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{token}", h.Redirect)
	mux.HandleFunc("GET /{token}/stats", h.Analytics)
	mux.HandleFunc("POST /", h.NewURL)

	return mux
}

func main() {
	store, err := initDatabase()
	if err != nil {
		slog.Error("failed to initialise database", "error", err)
		return
	}
	ctrl := controllers.New(store)
	mux := initMux(handlers.New(ctrl))

	const port = 8000
	slog.Info("starting server", "port", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), mux); err != nil {
		slog.Error("server failed to start", "err", err)
	}
}
