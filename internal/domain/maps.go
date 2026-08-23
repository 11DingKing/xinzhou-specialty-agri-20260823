package domain

func IndexLots(values []Lot) map[string]Lot {
	out := map[string]Lot{}
	for _, value := range values {
		out[value.ID] = value
	}
	return out
}
func IndexSilos(values []Silo) map[string]Silo {
	out := map[string]Silo{}
	for _, value := range values {
		out[value.ID] = value
	}
	return out
}
func IndexAlerts(values []Alert) map[string]Alert {
	out := map[string]Alert{}
	for _, value := range values {
		out[value.ID] = value
	}
	return out
}
