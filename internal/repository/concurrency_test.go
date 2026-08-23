package repository_test

import (
	"context"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/repository"
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/testutil"
	"sync"
	"testing"
	"time"
)

func TestConcurrentSiloHoldPreservesSingleWinner(t *testing.T) {
	database := testutil.Open(t)
	now := time.Now().UTC().Format(time.RFC3339Nano)
	testutil.Exec(t, database.SQL, "INSERT INTO silos(id,code,kind,status,capacity,version,created_at,updated_at) VALUES('race-silo','RACE-BAY','storage','available',1,1,?,?)", now, now)
	repo := repository.SiloRepository{DB: database.SQL}
	start := make(chan struct{})
	results := make(chan error, 2)
	var ready sync.WaitGroup
	ready.Add(2)
	for i := 0; i < 2; i++ {
		go func() { ready.Done(); <-start; results <- repo.Hold(context.Background(), "race-silo", 1, now) }()
	}
	ready.Wait()
	close(start)
	success := 0
	for i := 0; i < 2; i++ {
		if <-results == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("successes=%d", success)
	}
}
func TestConcurrentStockConsumeDoesNotOversell(t *testing.T) {
	database := testutil.Open(t)
	now := time.Now().UTC().Format(time.RFC3339Nano)
	testutil.Exec(t, database.SQL, "INSERT INTO stock_items(id,sku,description,quantity,safety_stock,version,updated_at) VALUES('race-item','RACE-PART','part',1,0,1,?)", now)
	repo := repository.StockRepository{DB: database.SQL}
	start := make(chan struct{})
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() {
			<-start
			tx, err := database.SQL.BeginTx(context.Background(), nil)
			if err == nil {
				_, err = repo.Consume(context.Background(), tx, "race-item", 1, 1, now)
			}
			if err == nil {
				err = tx.Commit()
			} else if tx != nil {
				_ = tx.Rollback()
			}
			results <- err
		}()
	}
	close(start)
	success := 0
	for i := 0; i < 2; i++ {
		if <-results == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("successes=%d", success)
	}
	var quantity int
	if err := database.SQL.QueryRow("SELECT quantity FROM stock_items WHERE id='race-item'").Scan(&quantity); err != nil {
		t.Fatal(err)
	}
	if quantity != 0 {
		t.Fatalf("quantity=%d", quantity)
	}
}
