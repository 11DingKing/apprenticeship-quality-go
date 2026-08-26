package service

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/repository"
)

type TrainingService struct{ Repo repository.Trainings }

func (s TrainingService) Add(ctx context.Context, pid int64, title string) (int64, error) {
	return s.Repo.Add(ctx, domain.Training{PlacementID: pid, Title: title})
}
func (s TrainingService) Complete(ctx context.Context, id int64) error { return s.Repo.Pass(ctx, id) }
func (s TrainingService) Pending(ctx context.Context, pid int64) (bool, error) {
	n, e := s.Repo.Pending(ctx, pid)
	return n > 0, e
}
