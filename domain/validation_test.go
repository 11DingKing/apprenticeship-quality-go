package domain

import (
	"testing"
	"time"
)

func TestValidation(t *testing.T) {
	good := User{Username: "u", PasswordHash: "12345678", Role: RoleStudent}
	if e := ValidateUser(good); e != nil {
		t.Fatal(e)
	}
	bad := good
	bad.Username = ""
	if ValidateUser(bad) == nil {
		t.Fatal("empty username")
	}
	p := Position{CompanyID: 1, Title: "T", Capacity: 1}
	if e := ValidatePosition(p); e != nil {
		t.Fatal(e)
	}
	p.Capacity = 0
	if ValidatePosition(p) == nil {
		t.Fatal("capacity")
	}
	pl := Placement{StudentID: 1, PositionID: 1, AgreementRef: "a", StartDate: time.Now()}
	if e := ValidatePlacement(pl); e != nil {
		t.Fatal(e)
	}
	ev := Evidence{PlacementID: 1, SubmittedBy: 1, Kind: "k", Summary: "s"}
	if e := ValidateEvidence(ev); e != nil {
		t.Fatal(e)
	}
}
func TestTimeWindow(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	for _, c := range []struct {
		t  time.Time
		ok bool
	}{{start, true}, {end, true}, {start.Add(-time.Nanosecond), false}, {end.Add(time.Nanosecond), false}} {
		if WithinWindow(c.t, start, end) != c.ok {
			t.Fatal(c)
		}
	}
}
func TestPolicies(t *testing.T) {
	if !CanSubmit(RoleStudent, PlacementActive) || CanSubmit(RoleStudent, PlacementDraft) {
		t.Fatal("submit policy")
	}
	if !CanReportSafety(RoleSafety) || CanReportSafety(RoleTeacher) {
		t.Fatal("safety policy")
	}
	if !CanAward(RoleAdmin) || CanAward(RoleStudent) {
		t.Fatal("award policy")
	}
	if !VisibleConfidential(RoleAdmin) || VisibleConfidential(RoleStudent) {
		t.Fatal("visibility")
	}
}
