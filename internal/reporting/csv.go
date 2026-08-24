package reporting

import (
	"encoding/csv"
	"io"
	"strconv"
	"time"
)

func WriteStock(w io.Writer, items []StockWarning) error {
	writer := csv.NewWriter(w)
	if err := writer.Write([]string{"sku", "quantity", "safety_stock"}); err != nil {
		return err
	}
	for _, item := range items {
		if err := writer.Write([]string{item.SKU, strconv.Itoa(item.Quantity), strconv.Itoa(item.SafetyStock)}); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}
func WriteWindow(w io.Writer, start, end time.Time) error {
	writer := csv.NewWriter(w)
	defer writer.Flush()
	return writer.Write([]string{start.UTC().Format(time.RFC3339), end.UTC().Format(time.RFC3339)})
}
