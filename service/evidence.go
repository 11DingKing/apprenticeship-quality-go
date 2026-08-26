package service

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/repository"
	"time"
)

type EvidenceService struct {
	Evidence   repository.Evidence
	Placements repository.Placements
	Jobs       repository.Jobs
}

func (s EvidenceService) Submit(ctx context.Context, actor, pid int64, kind, summary string) (int64, error) {
	p, e := s.Placements.Get(ctx, pid)
	if e != nil {
		return 0, e
	}
	if p.Status != domain.PlacementActive {
		return 0, domain.ErrInvalidState
	}
	id, e := s.Evidence.Add(ctx, domain.Evidence{PlacementID: pid, Kind: kind, Summary: summary, Status: domain.EvidenceSubmitted, SubmittedBy: actor, SubmittedAt: time.Now().UTC()})
	if e == nil {
		e = s.Jobs.Enqueue(ctx, "evidence.notify", string(rune(id)))
	}
	return id, e
}
func (s EvidenceService) Review(ctx context.Context, actor, id int64, ok bool) error {
	st := domain.EvidenceRejected
	if ok {
		st = domain.EvidenceAccepted
	}
	return s.Evidence.Review(ctx, id, actor, st)
}
