package main

import (
	"context"
	"github.com/11DingKing/apprenticeship-quality-go/auth"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
	"github.com/11DingKing/apprenticeship-quality-go/repository"
	"time"
)

func seed(ctx context.Context, u repository.Users, c repository.CompanyStore, p repository.Positions) error {
	_, e := u.Create(ctx, domain.User{Username: "teacher", DisplayName: "实习教师", Role: domain.RoleTeacher, PasswordHash: auth.PasswordHash("teacher"), Active: true, CreatedAt: time.Now().UTC()})
	return e
}
