package imports

import (
	"encoding/json"
	"io"
)

func DecodeJSON(r io.Reader) ([]LotRow, error) {
	var rows []LotRow
	err := json.NewDecoder(r).Decode(&rows)
	return rows, err
}
func EncodeJSON(w io.Writer, rows []LotRow) error { return json.NewEncoder(w).Encode(rows) }
