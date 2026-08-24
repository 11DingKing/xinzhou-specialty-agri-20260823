package httpapi

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"net/http"
)

func (s *Server) consumeStock(w http.ResponseWriter, r *http.Request, u domain.User) {
	var in struct {
		SKU, OrderID string
		Quantity     int
	}
	if err := decode(r, &in); err != nil {
		writeError(w, err)
		return
	}
	x, err := s.services.Stock.Consume(r.Context(), u.ID, requestIDFrom(r.Context()), in.SKU, in.OrderID, in.Quantity)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, x)
}
