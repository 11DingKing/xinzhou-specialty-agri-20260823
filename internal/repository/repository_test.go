package repository_test

import (
	"context"
	"errors"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/domain"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/testutil"
	"testing"
	"time"
)

func TestLotRepositoryLifecycle(t *testing.T) {
	database := testutil.Open(t)
	repo := repository.LotRepository{DB: database.SQL}
	now := time.Now().UTC()
	lot := domain.Lot{ID: "r1", Code: "ROBOT-1", Name: "Runner", Model: "M1", Status: domain.LotRegistered, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := repo.Insert(context.Background(), lot); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Get(context.Background(), lot.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Code != lot.Code {
		t.Fatalf("got %+v", got)
	}
	if _, err := repo.UpdateStatus(context.Background(), lot.ID, lot.Status, domain.LotActive, lot.Version, now.Add(time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.UpdateStatus(context.Background(), lot.ID, domain.LotActive, domain.LotRetired, 1, now.Format(time.RFC3339Nano)); err == nil {
		t.Fatal("stale version accepted")
	}
}
func TestSiloAndColdpackConditions(t *testing.T) {
	database := testutil.Open(t)
	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339Nano)
	testutil.Exec(t, database.SQL, "INSERT INTO coldpacks(id,code,capacity_wh,charge_percent,health_percent,status,version,created_at,updated_at) VALUES('b1','BAT-1',1000,80,95,'available',1,?,?)", now, now)
	testutil.Exec(t, database.SQL, "INSERT INTO silos(id,code,kind,status,capacity,version,created_at,updated_at) VALUES('silo1','CHARGE-2','charging','available',1,1,?,?)", now, now)
	coldpacks, err := (repository.ColdpackRepository{DB: database.SQL}).ListAvailable(ctx, 80)
	if err != nil || len(coldpacks) < 1 {
		t.Fatalf("coldpacks=%v err=%v", coldpacks, err)
	}
	found := false
	for _, coldpack := range coldpacks {
		found = found || coldpack.ID == "b1"
	}
	if !found {
		t.Fatalf("inserted coldpack missing from result: %v", coldpacks)
	}
	silos, err := (repository.SiloRepository{DB: database.SQL}).ListAvailable(ctx, "charging")
	if err != nil || len(silos) < 1 {
		t.Fatalf("silos=%v err=%v", silos, err)
	}
	if err = (repository.SiloRepository{DB: database.SQL}).Hold(ctx, "silo1", 1, now); err != nil {
		t.Fatal(err)
	}
	if err = (repository.SiloRepository{DB: database.SQL}).Hold(ctx, "silo1", 2, now); err == nil {
		t.Fatal("second hold accepted")
	}
}
func TestStockConditionalConsume(t *testing.T) {
	database := testutil.Open(t)
	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339Nano)
	testutil.Exec(t, database.SQL, "INSERT INTO stock_items(id,sku,description,quantity,safety_stock,version,updated_at) VALUES('i1','PART-1','part',5,2,1,?)", now)
	item, err := (repository.StockRepository{DB: database.SQL}).GetBySKU(ctx, "PART-1")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := database.SQL.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	updated, err := (repository.StockRepository{DB: database.SQL}).Consume(ctx, tx, item.ID, 3, item.Version, now)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Quantity != 2 {
		t.Fatalf("quantity=%d", updated.Quantity)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	tx, err = database.SQL.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = (repository.StockRepository{DB: database.SQL}).Consume(ctx, tx, item.ID, 1, item.Version, now); err == nil {
		t.Fatal("stale consume accepted")
	}
	_ = tx.Rollback()
}
func TestOutboxFlow(t *testing.T) {
	database := testutil.Open(t)
	repo := repository.OutboxRepository{DB: database.SQL}
	ctx := context.Background()
	now := time.Now().UTC()
	tx, _ := database.SQL.BeginTx(ctx, nil)
	if err := repo.Enqueue(ctx, tx, domain.OutboxJob{ID: "job1", Topic: "lot.updated", Payload: "{}", AvailableAt: now, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	jobs, err := repo.Claim(ctx, now, 10, "repository-test", time.Minute)
	if err != nil || len(jobs) != 1 {
		t.Fatalf("jobs=%v err=%v", jobs, err)
	}
	if err = repo.MarkDone(ctx, "job1", "repository-test", now); err != nil {
		t.Fatal(err)
	}
}

func TestOutboxLeasePreventsDuplicateClaimsAndExpires(t *testing.T) {
	database := testutil.Open(t)
	repo := repository.OutboxRepository{DB: database.SQL}
	ctx := context.Background()
	now := time.Now().UTC()
	tx, err := database.SQL.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Enqueue(ctx, tx, domain.OutboxJob{ID: "leased-job", Topic: "lot.checked_in", Payload: "{}", AvailableAt: now, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	first, err := repo.Claim(ctx, now, 1, "worker-a", time.Minute)
	if err != nil || len(first) != 1 {
		t.Fatalf("first=%v err=%v", first, err)
	}
	second, err := repo.Claim(ctx, now, 1, "worker-b", time.Minute)
	if err != nil || len(second) != 0 {
		t.Fatalf("duplicate claim=%v err=%v", second, err)
	}
	if err := repo.MarkDone(ctx, "leased-job", "worker-b", now); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("foreign owner completed lease: %v", err)
	}
	reclaimed, err := repo.Claim(ctx, now.Add(2*time.Minute), 1, "worker-b", time.Minute)
	if err != nil || len(reclaimed) != 1 {
		t.Fatalf("reclaimed=%v err=%v", reclaimed, err)
	}
	if err := repo.MarkDone(ctx, "leased-job", "worker-b", now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
}
