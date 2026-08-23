package domain

import "time"

type User struct {
	ID, Email, Name, Role string
	Disabled              bool
	CreatedAt             time.Time
}
type Session struct {
	ID, UserID, TokenHash string
	ExpiresAt, RevokedAt  *time.Time
	CreatedAt             time.Time
}
type Lot struct {
	ID, Code, Name, Model   string
	Status                  LotStatus
	ColdpackID, CurrentSiloID string
	Version                 int
	CreatedAt, UpdatedAt    time.Time
}
type Coldpack struct {
	ID, Code             string
	CapacityWh           int
	ChargePercent        int
	HealthPercent        int
	Status               string
	Version              int
	CreatedAt, UpdatedAt time.Time
}
type Silo struct {
	ID, Code, Kind, Status string
	Capacity               int
	CurrentLotID         string
	Version                int
	CreatedAt, UpdatedAt   time.Time
}
type Reservation struct {
	ID, LotID, SiloID, ColdpackID, Kind string
	StartsAt, EndsAt                    time.Time
	Status                              ReservationStatus
	IdempotencyKey                      string
	Version                             int
	CreatedAt, UpdatedAt                time.Time
}
type InspectionOrder struct {
	ID, LotID, TechnicianID, SiloID, Summary string
	Status                                    InspectionStatus
	FailureCode                               string
	Version                                   int
	OpenedAt, UpdatedAt, ClosedAt             *time.Time
}
type StockItem struct {
	ID, SKU, Description           string
	Quantity, SafetyStock, Version int
	UpdatedAt                      time.Time
}
type StockMovement struct {
	ID, ItemID, OrderID, ActorID string
	Delta                        int
	Reason                       string
	CreatedAt                    time.Time
}
type Alert struct {
	ID, LotID, Kind, Severity, Message string
	Status                               string
	CreatedAt, AcknowledgedAt            *time.Time
}
type AuditEvent struct {
	ID, ActorID, RequestID, ObjectType, ObjectID, Action, Result string
	Metadata                                                     string
	CreatedAt                                                    time.Time
}
type OutboxJob struct {
	ID, Topic, Payload string
	Attempts           int
	AvailableAt        time.Time
	ProcessedAt        *time.Time
	LastError          string
	CreatedAt          time.Time
}
