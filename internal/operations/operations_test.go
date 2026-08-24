package operations_test

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/operations"
	"testing"
	"time"
)

func TestDispatchAndQueue(t *testing.T) {
	lots := []domain.Lot{{ID: "1", Status: domain.LotActive}, {ID: "2", Status: domain.LotActive, ColdpackID: "b"}, {ID: "3", Status: domain.LotRetired}}
	dispatches := operations.Rank(lots)
	if len(dispatches) != 2 || dispatches[0].LotID != "1" {
		t.Fatalf("dispatches=%v", dispatches)
	}
	silo := domain.Silo{ID: "silo", Status: "available"}
	assigned, err := operations.Assign(dispatches[0], silo)
	if err != nil || assigned.SiloID != "silo" {
		t.Fatalf("assigned=%v err=%v", assigned, err)
	}
	queue := &operations.LotQueue{}
	queue.Push(lots[0])
	if queue.Len() != 1 {
		t.Fatal("queue length wrong")
	}
	if _, ok := queue.Pop(); !ok {
		t.Fatal("queue pop failed")
	}
}
func TestIncidentAndIsolation(t *testing.T) {
	at := time.Now().UTC()
	incident, err := operations.OpenIncident("lot", "critical", "overheat", at)
	if err != nil {
		t.Fatal(err)
	}
	if err = incident.Resolve(at.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err = incident.Resolve(at.Add(2 * time.Minute)); err == nil {
		t.Fatal("incident resolved twice")
	}
	record, err := operations.Isolate(domain.Lot{ID: "r", Status: domain.LotActive}, "operator", "thermal alarm", at)
	if err != nil || record.LotID != "r" {
		t.Fatalf("record=%+v err=%v", record, err)
	}
}
func TestTelemetry(t *testing.T) {
	buffer := operations.NewTelemetryBuffer(2)
	at := time.Now()
	buffer.Add(operations.TelemetrySample{LotID: "r", At: at, Voltage: 1})
	buffer.Add(operations.TelemetrySample{LotID: "r", At: at.Add(time.Second), Voltage: 2})
	buffer.Add(operations.TelemetrySample{LotID: "r", At: at.Add(2 * time.Second), Voltage: 3})
	if _, ok := buffer.Latest("r"); !ok {
		t.Fatal("latest missing")
	}
	if len(buffer.Since("r", at.Add(time.Second))) != 2 {
		t.Fatal("since filter wrong")
	}
}
