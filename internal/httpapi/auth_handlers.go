package httpapi

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"net/http"
	"strings"
)

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Password string }
	if err := decode(r, &in); err != nil {
		writeError(w, err)
		return
	}
	u, token, err := s.services.Auth.Login(r.Context(), in.Email, in.Password)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"token": token, "expires_in": int(s.services.Auth.SessionTTL.Seconds()), "user": u})
}
func (s *Server) logout(w http.ResponseWriter, r *http.Request, u domain.User) {
	token := r.Header.Get("Authorization")
	if err := s.services.Auth.Logout(r.Context(), strings.TrimPrefix(token, "Bearer ")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"status": "logged_out"})
}
