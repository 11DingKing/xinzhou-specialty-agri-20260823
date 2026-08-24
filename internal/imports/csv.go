package imports

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

type LotRow struct{ Code, Name, Model string }

func ReadLots(r io.Reader) ([]LotRow, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = 3
	header, err := reader.Read()
	if err != nil {
		return nil, err
	}
	for i := range header {
		header[i] = strings.ToLower(strings.TrimSpace(header[i]))
	}
	if strings.Join(header, ",") != "code,name,model" {
		return nil, fmt.Errorf("unexpected lot header")
	}
	rows := []LotRow{}
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		row := LotRow{Code: strings.TrimSpace(record[0]), Name: strings.TrimSpace(record[1]), Model: strings.TrimSpace(record[2])}
		if row.Code == "" || row.Name == "" || row.Model == "" {
			return nil, fmt.Errorf("lot row is incomplete")
		}
		rows = append(rows, row)
	}
	return rows, nil
}
