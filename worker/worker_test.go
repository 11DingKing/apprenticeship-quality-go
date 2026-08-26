package worker

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/repository"
	"github.com/11DingKing/apprenticeship-quality-go/storage"
	"testing"
	"time"
)

func TestWorkerCompletesJob(t *testing.T) {
	ctx := context.Background()
	db, e := storage.Open(ctx, ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = storage.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	jobs := repository.Jobs{DB: db.SQL}
	if e = jobs.Enqueue(ctx, "notify", "x"); e != nil {
		t.Fatal(e)
	}
	w := &Worker{Jobs: jobs, Stop: make(chan struct{})}
	w.once(ctx)
	var n int
	if e = db.SQL.QueryRow("SELECT count(*) FROM jobs WHERE completed_at IS NOT NULL").Scan(&n); e != nil || n != 1 {
		t.Fatalf("completed=%d", n)
	}
}
func TestWorkerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	jobs := repository.Jobs{}
	w := &Worker{Jobs: jobs, Stop: make(chan struct{})}
	cancel()
	done := make(chan struct{})
	go func() { w.Run(ctx); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker did not stop")
	}
}
func TestProcessContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if process(ctx, "x", "y") == nil {
		t.Fatal("expected cancellation")
	}
}
