package service

import (
 "testing"
 "github.com/11DingKing/apprenticeship-quality-go/domain"
)

func TestSafetyReporterAllowsSafetyManager(t *testing.T) {
 if err := RequireSafetyReporter(domain.RoleSafety); err != nil {
  t.Fatalf("safety manager denied: %v", err)
 }
 if err := RequireSafetyReporter(domain.RoleTeacher); err == nil {
  t.Fatal("teacher unexpectedly allowed to report restricted safety event")
 }
}
