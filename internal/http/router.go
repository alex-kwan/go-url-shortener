package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"go-url-shortener/internal/service"
)

type Router struct {
	service service.URLService
}

type shortenRequest struct {
	URL         string `json:"url"`
	CustomAlias string `json:"custom_alias,omitempty"`
	ExpiresAt   string `json:"expires_at,omitempty"`
}

type shortenResponse struct {
	Code        string  `json:"code"`
	ShortURL    string  `json:"short_url"`
	OriginalURL string  `json:"original_url"`
	ExpiresAt   *string `json:"expires_at,omitempty"`
}

func NewRouter(urlService service.URLService) http.Handler {
	r := &Router{service: urlService}

	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(30 * time.Second))

	router.Get("/healthz", r.healthz)
	router.Get("/readyz", r.readyz)
	router.Handle("/metrics", promhttp.Handler())
	router.Post("/api/v1/shorten", r.shorten)
	router.Get("/{code}", r.redirect)

	return router
}

func (r *Router) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (r *Router) readyz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (r *Router) shorten(w http.ResponseWriter, req *http.Request) {
	var payload shortenRequest
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	expiresAt, err := parseOptionalTime(payload.ExpiresAt)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid expires_at; expected RFC3339"})
		return
	}

	record, err := r.service.Create(service.CreateURLInput{
		OriginalURL: payload.URL,
		CustomAlias: payload.CustomAlias,
		ExpiresAt:   expiresAt,
	})
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidURL), errors.Is(err, service.ErrInvalidAlias), errors.Is(err, service.ErrInvalidExpiry):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		case errors.Is(err, service.ErrAliasExists):
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		default:
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create short url"})
		}
		return
	}

	baseURL := strings.TrimRight(getBaseURL(req), "/")
	resp := shortenResponse{
		Code:        record.Code,
		ShortURL:    baseURL + "/" + record.Code,
		OriginalURL: record.OriginalURL,
	}

	if record.ExpiresAt != nil {
		raw := record.ExpiresAt.UTC().Format(time.RFC3339)
		resp.ExpiresAt = &raw
	}

	writeJSON(w, http.StatusCreated, resp)
}

func (r *Router) redirect(w http.ResponseWriter, req *http.Request) {
	code := chi.URLParam(req, "code")
	record, err := r.service.Resolve(code)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			http.NotFound(w, req)
		case errors.Is(err, service.ErrExpired):
			writeJSON(w, http.StatusGone, map[string]string{"error": "short url expired"})
		default:
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to resolve short url"})
		}
		return
	}

	http.Redirect(w, req, record.OriginalURL, http.StatusFound)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func parseOptionalTime(raw string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, err
	}
	parsed = parsed.UTC()
	return &parsed, nil
}

func getBaseURL(req *http.Request) string {
	if req.TLS != nil {
		return "https://" + req.Host
	}
	if forwardedProto := req.Header.Get("X-Forwarded-Proto"); forwardedProto != "" {
		return forwardedProto + "://" + req.Host
	}
	return "http://" + req.Host
}
