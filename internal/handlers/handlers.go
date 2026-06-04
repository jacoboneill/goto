package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/jacoboneill/goto/internal/controllers"
)

type Controller interface {
	Redirect(context.Context, string) (string, error)
	RedirectTimestamp(context.Context, string) error
	NewURL(context.Context, string, *string) (string, error)
	Analytics(context.Context, string) (*controllers.Analytics, error)
}

type Handler struct {
	controller Controller
}

type (
	NewURLRequest struct {
		URL   *string `json:"url"`
		Title *string `json:"title"`
	}
	NewURLResponse struct {
		Token string `json:"token"`
	}
)

var (
	ErrInvalidURL       = errors.New("URL missing from request body")
	ErrParseRequestURI  = errors.New("error when calling url.ParseRequestURI")
	ErrInvalidURLScheme = errors.New("invalid url scheme")
)

func New(c Controller) *Handler {
	return &Handler{controller: c}
}

func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	token := r.PathValue("token")

	url, err := h.controller.Redirect(ctx, token)
	if err != nil {
		if errors.Is(err, controllers.ErrTokenNotFound) {
			slog.Warn("user attempted to request with an invalid token", "token", token)
			http.Error(w, "resource not found", http.StatusNotFound)
		} else {
			slog.Error("server failed to use redirect controller", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	slog.Info("user redirected", "url", url)
	if err := h.controller.RedirectTimestamp(ctx, token); err != nil {
		slog.Error("server failed to save timestamp", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, url, http.StatusFound)
}

func (h *Handler) NewURL(w http.ResponseWriter, r *http.Request) {
	if contentType := r.Header.Get("Content-Type"); contentType != "application/json" {
		slog.Warn("user attempted to request with invalid Content-Type", "Content-Type", contentType)
		http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
		return
	}

	var payload NewURLRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		slog.Warn("server failed to decode JSON body", "body", r.Body, "error", err)
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	url, err := validateURL(payload.URL)
	if err != nil {
		var msg string
		if errors.Is(err, ErrInvalidURL) {
			slog.Warn("user attempted to request with no URL")
			msg = "invalid JSON"
		} else {
			slog.Warn("user attempted to request with bad URL", "url", url, "error", err)
			msg = "invalid URL"
		}
		http.Error(w, msg, http.StatusBadRequest)
		return
	}

	token, err := h.controller.NewURL(r.Context(), url, payload.Title)
	if err != nil {
		if errors.Is(err, controllers.ErrUniqueTokenGeneration) {
			slog.Error("server failed to generate a unique token", "error", err)
		} else {
			slog.Error("an unknown error occured when creating a new URL", "error", err)
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(NewURLResponse{Token: token}); err != nil {
		slog.Error("server failed to encode JSON body", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	} else {
		slog.Info("new url created", "url", url, "token", token)
	}
}

func (h *Handler) Analytics(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	analytics, err := h.controller.Analytics(r.Context(), token)
	if err != nil {
		if errors.Is(err, controllers.ErrTokenNotFound) {
			slog.Warn("user attempted to get analytics of non-existent token", "token", token)
			http.Error(w, "resource not found", http.StatusNotFound)
		} else {
			slog.Error("internal server error", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	slog.Info("user requested stats", "token", token)
	w.Header().Set("Content-Type", "text/plain")
	if _, err := w.Write([]byte(analyticsDashboardBuilder(token, analytics))); err != nil {
		slog.Error("server failed to respond", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
