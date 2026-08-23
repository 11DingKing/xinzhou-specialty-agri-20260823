package httpapi

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"net/http"
)

func (s *Server) listInspection(w http.ResponseWriter, r *http.Request, u domain.User) {
	items, err := s.services.Inspection.Repo.List(r.Context(), r.URL.Query().Get("status"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"orders": items})
}
func (s *Server) openInspection(w http.ResponseWriter, r *http.Request, u domain.User) {
	var in struct{ LotID, SiloID, Summary string }
	if err := decode(r, &in); err != nil {
		writeError(w, err)
		return
	}
	x, err := s.services.Inspection.Open(r.Context(), u.ID, requestIDFrom(r.Context()), in.LotID, in.SiloID, in.Summary)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 201, x)
}
func (s *Server) transitionInspection(w http.ResponseWriter, r *http.Request, u domain.User) {
	var in struct{ Status domain.InspectionStatus }
	if err := decode(r, &in); err != nil {
		writeError(w, err)
		return
	}
	x, err := s.services.Inspection.Transition(r.Context(), r.PathValue("id"), in.Status)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, x)
}
