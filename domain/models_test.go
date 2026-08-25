package domain

import (
	"testing"
	"time"
)

func TestModelConstruction(t *testing.T) {
	now := time.Now()
	models := []any{
		User{ID: 1, Username: "u", DisplayName: "U", Role: RoleStudent, Active: true, CreatedAt: now},
		Session{ID: "s", UserID: 1, ExpiresAt: now}, Company{ID: 1, Name: "C", City: "X", Active: true, CreatedAt: now},
		Position{ID: 1, CompanyID: 1, Title: "T", Capacity: 2, Version: 1, Active: true}, Student{ID: 1, UserID: 1, Name: "S", Major: "M", Eligible: true},
		Placement{ID: 1, StudentID: 1, PositionID: 1, Status: PlacementDraft, StartDate: now, Version: 1}, Training{ID: 1, PlacementID: 1, Title: "Safety"},
		Attendance{ID: 1, PlacementID: 1, WorkDate: now, Location: "remote", Minutes: 60}, Evidence{ID: 1, PlacementID: 1, Kind: "report", Summary: "x", Status: EvidenceSubmitted, SubmittedBy: 1, SubmittedAt: now},
		SafetyEvent{ID: 1, PlacementID: 1, Severity: "low", Description: "x", ReportedAt: now, Confidential: true}, AuditEvent{ID: 1, Action: "x", Entity: "y", CreatedAt: now}, Job{ID: 1, Kind: "x", Payload: "y", AvailableAt: now},
	}
	if len(models) != 12 {
		t.Fatal("model count")
	}
	for i, m := range models {
		if m == nil {
			t.Fatalf("nil model %d", i)
		}
	}
}
func TestStatusValues(t *testing.T) {
	values := []PlacementStatus{PlacementDraft, PlacementSigned, PlacementTraining, PlacementActive, PlacementCompleted, PlacementTerminated}
	seen := map[PlacementStatus]bool{}
	for _, v := range values {
		if seen[v] {
			t.Fatal("duplicate")
		}
		seen[v] = true
	}
	if len(seen) != 6 {
		t.Fatal("statuses")
	}
}
