package httpapi

import (
	"encoding/json"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"net/http"
)

func (s *Server) listAlerts(w http.ResponseWriter, r *http.Request, u domain.User) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"alerts":[`))
	first := true
	err := s.services.Alerts.Repo.ForEachOpen(r.Context(), func(a domain.Alert) error {
		if !first {
			_, _ = w.Write([]byte(","))
		}
		first = false
		item, err := json.Marshal(a)
		if err != nil {
			return err
		}
		_, err = w.Write(item)
		return err
	})
	if err != nil {
		writeError(w, err)
		return
	}
	_, _ = w.Write([]byte("]}\n"))
}
