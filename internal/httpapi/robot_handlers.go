package httpapi

import (
	"fmt"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"net/http"
)

func (s *Server) listLots(w http.ResponseWriter, r *http.Request, u domain.User) {
	items, err := s.services.Lots.Repo.List(r.Context(), r.URL.Query().Get("status"), 50)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"lots": items})
}
func (s *Server) createLot(w http.ResponseWriter, r *http.Request, u domain.User) {
	var in struct{ Code, Name, Model string }
	if err := decode(r, &in); err != nil {
		writeError(w, err)
		return
	}
	x, err := s.services.Lots.Register(r.Context(), u.ID, requestIDFrom(r.Context()), in.Code, in.Name, in.Model)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 201, x)
}
func (s *Server) transitionLot(w http.ResponseWriter, r *http.Request, u domain.User) {
	var in struct{ Status domain.LotStatus }
	if err := decode(r, &in); err != nil {
		writeError(w, err)
		return
	}
	x, err := s.services.Lots.Transition(r.Context(), r.PathValue("id"), in.Status, requestIDFrom(r.Context()))
	if err != nil {
		wrappedErr := fmt.Errorf("transition lot request: %v", err)
		writeError(w, wrappedErr)
		return
	}
	writeJSON(w, 200, x)
}
