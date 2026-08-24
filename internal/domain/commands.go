package domain

import "time"

type RegisterLotCommand struct{ ActorID, RequestID, Code, Name, Model string }
type ReserveResourceCommand struct {
	ActorID, RequestID, LotID, SiloID, ColdpackID, Kind, IdempotencyKey string
	StartsAt, EndsAt                                                    time.Time
}
type OpenInspectionCommand struct{ ActorID, RequestID, LotID, SiloID, Summary string }
type ConsumeStockCommand struct {
	ActorID, RequestID, SKU, OrderID string
	Quantity                         int
}

func (c RegisterLotCommand) Valid() error   { return ValidateIdentity(c.Code, c.Name, c.Model) }
func (c ReserveResourceCommand) Valid() error { return ValidateWindow(c.StartsAt, c.EndsAt) }
func (c OpenInspectionCommand) Valid() error {
	if c.LotID == "" || c.SiloID == "" || c.Summary == "" {
		return ErrInvalid
	}
	return nil
}
func (c ConsumeStockCommand) Valid() error {
	if c.SKU == "" || c.Quantity <= 0 {
		return ErrInvalid
	}
	return nil
}
