package httpapi

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"net/http"
	"time"
)

func (s *Server) listReservations(w http.ResponseWriter, r *http.Request, u domain.User) {
	items, err := s.services.Reservations.Repo.List(r.Context(), r.URL.Query().Get("lot_id"), r.URL.Query().Get("status"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"reservations": items})
}
func (s *Server) createReservation(w http.ResponseWriter, r *http.Request, u domain.User) {
	var in struct{ LotID, SiloID, ColdpackID, Kind, IdempotencyKey, StartsAt, EndsAt string }
	if err := decode(r, &in); err != nil {
		writeError(w, err)
		return
	}
	start, err := time.Parse(time.RFC3339, in.StartsAt)
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	end, err := time.Parse(time.RFC3339, in.EndsAt)
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	x, err := s.services.Reservations.Create(r.Context(), u.ID, requestIDFrom(r.Context()), in.LotID, in.SiloID, in.ColdpackID, in.Kind, in.IdempotencyKey, start, end)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 201, x)
}

func (s *Server) autoAllocate(w http.ResponseWriter, r *http.Request, u domain.User) {
	var in struct {
		LotID, Kind, IdempotencyKey, StartsAt, EndsAt string
	}
	if err := decode(r, &in); err != nil {
		writeError(w, err)
		return
	}
	start, err := time.Parse(time.RFC3339, in.StartsAt)
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	end, err := time.Parse(time.RFC3339, in.EndsAt)
	if err != nil {
		writeError(w, domain.ErrInvalid)
		return
	}
	allocation, err := s.services.Reservations.AutoAllocate(r.Context(), u.ID, requestIDFrom(r.Context()), in.LotID, in.Kind, in.IdempotencyKey, start, end)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, allocation)
}
