package worker

import (
	"context"
	"errors"
	"github.com/11DingKing/apprenticeship-quality-go/repository"
	"log/slog"
	"time"
)

type Worker struct {
	Jobs repository.Jobs
	Stop chan struct{}
}

func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(300 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-w.Stop:
			return
		case <-ticker.C:
			w.once(ctx)
		}
	}
}
func (w *Worker) once(ctx context.Context) {
	j, e := w.Jobs.Claim(ctx)
	if e != nil {
		return
	}
	if e = process(ctx, j.Kind, j.Payload); e != nil {
		_ = w.Jobs.Fail(ctx, j.ID, e.Error())
		if j.Attempts >= 0 {
			_ = w.Jobs.Finish(ctx, j.ID)
		}
		if ctx.Err() != nil {
			return
		}
		slog.Error("job failed", "id", j.ID, "error", e)
		return
	}
	_ = w.Jobs.Finish(ctx, j.ID)
}
func process(ctx context.Context, kind, payload string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if kind == "" {
		return errors.New("empty job kind")
	}
	return nil
}
