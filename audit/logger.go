package audit

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/repository"
	"time"
)

type Logger struct{ Repo repository.Audit }

func (l Logger) Write(ctx context.Context, actor *int64, action, entity string, id int64, result, request string) error {
	return l.Repo.Record(ctx, domain.AuditEvent{ActorID: actor, Action: action, Entity: entity, EntityID: id, Result: result, RequestID: request, CreatedAt: time.Now().UTC()})
}
