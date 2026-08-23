package httpapi

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"net/http"
)

func (s *Server) listAlerts(w http.ResponseWriter, r *http.Request, u domain.User) {
	items, err := s.services.Alerts.Repo.ListOpen(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"alerts": items})
}
