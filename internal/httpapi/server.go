package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/service"
	"github.com/google/uuid"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type Services struct {
	Auth         service.AuthService
	Lots       service.LotService
	Reservations service.ReservationService
	Inspection  service.InspectionService
	Stock    service.StockService
	Alerts       service.AlertService
	Health       func(context.Context) error
}
type Server struct {
	services Services
	logger   *slog.Logger
	http     *http.Server
}

func New(addr string, s Services, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	x := &Server{services: s, logger: logger}
	x.http = &http.Server{Addr: addr, Handler: x.routes(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second}
	return x
}
func (s *Server) Handler() http.Handler              { return s.http.Handler }
func (s *Server) ListenAndServe() error              { return s.http.ListenAndServe() }
func (s *Server) Shutdown(ctx context.Context) error { return s.http.Shutdown(ctx) }
func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /readyz", s.ready)
	mux.HandleFunc("POST /api/v1/auth/login", s.login)
	mux.Handle("POST /api/v1/auth/logout", s.withAuth(s.logout))
	mux.Handle("GET /api/v1/lots", s.withAuth(s.listLots))
	mux.Handle("POST /api/v1/lots", s.withAuth(s.createLot))
	mux.Handle("POST /api/v1/lots/{id}/status", s.withAuth(s.transitionLot))
	mux.Handle("GET /api/v1/reservations", s.withAuth(s.listReservations))
	mux.Handle("POST /api/v1/reservations", s.withAuth(s.createReservation))
	mux.Handle("POST /api/v1/allocations/auto", s.withRole("operator", s.autoAllocate))
	mux.Handle("POST /api/v1/inspection", s.withRole("technician", s.openInspection))
	mux.Handle("GET /api/v1/inspection", s.withAuth(s.listInspection))
	mux.Handle("POST /api/v1/inspection/{id}/status", s.withRole("technician", s.transitionInspection))
	mux.Handle("POST /api/v1/stock/consume", s.withRole("technician", s.consumeStock))
	mux.Handle("GET /api/v1/alerts", s.withAuth(s.listAlerts))
	return requestID(recoverer(s.logger, mux))
}

type principalKey struct{}

func principal(ctx context.Context) domain.User {
	u, _ := ctx.Value(principalKey{}).(domain.User)
	return u
}
func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = uuid.NewString()
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey{}, id)))
	})
}

type requestIDKey struct{}

func requestIDFrom(ctx context.Context) string { v, _ := ctx.Value(requestIDKey{}).(string); return v }
func recoverer(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if value := recover(); value != nil {
				logger.Error("panic recovered", "request_id", requestIDFrom(r.Context()), "error", value)
				writeError(w, domain.NewError("internal", "internal server error"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
func (s *Server) withAuth(next func(http.ResponseWriter, *http.Request, domain.User)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		u, err := s.services.Auth.Authenticate(r.Context(), token)
		if err != nil {
			writeError(w, domain.ErrUnauthorized)
			return
		}
		next(w, r, u)
	})
}
func (s *Server) withRole(role string, next func(http.ResponseWriter, *http.Request, domain.User)) http.Handler {
	return s.withAuth(func(w http.ResponseWriter, r *http.Request, u domain.User) {
		if u.Role != role {
			writeError(w, domain.ErrForbidden)
			return
		}
		next(w, r, u)
	})
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"status": "ok"})
}
func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	if s.services.Health != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := s.services.Health(ctx); err != nil {
			writeError(w, domain.WrapError("not_ready", "database is not ready", err))
			return
		}
	}
	writeJSON(w, 200, map[string]any{"status": "ready"})
}
func decode(r *http.Request, dst any) error {
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(dst); err != nil {
		return domain.WrapError("invalid_json", "request body is invalid", err)
	}
	return nil
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	var app *domain.AppError
	if errors.As(err, &app) {
		switch app.Code {
		case "unauthorized":
			status = 401
		case "forbidden":
			status = 403
		case "not_found":
			status = 404
		case "invalid_request", "invalid_json":
			status = 400
		case "conflict", "invalid_transition", "silo_conflict", "coldpack_conflict", "idempotency_conflict", "lot_not_ready", "allocation_conflict":
			status = 409
		case "unavailable", "no_compatible_silo", "no_healthy_coldpack":
			status = 503
		case "not_ready":
			status = 503
		}
		writeJSON(w, status, map[string]any{"error": map[string]string{"code": app.Code, "message": app.Message, "request_id": w.Header().Get("X-Request-ID")}})
		return
	}
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": "internal", "message": "internal server error", "request_id": w.Header().Get("X-Request-ID")}})
}
