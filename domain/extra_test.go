package domain

import (
	"testing"
	"time"
)

func TestValidationErrors(t *testing.T) {
	if ValidatePosition(Position{}) == nil {
		t.Fatal("position")
	}
	if ValidatePlacement(Placement{}) == nil {
		t.Fatal("placement")
	}
	if ValidateEvidence(Evidence{}) == nil {
		t.Fatal("evidence")
	}
	if WithinWindow(time.Now(), time.Now().Add(time.Hour), time.Now().Add(2*time.Hour)) {
		t.Fatal("window")
	}
}
func TestRoleMatrix(t *testing.T) {
	roles := []Role{RoleStudent, RoleTeacher, RoleMentor, RoleSafety, RoleAdmin}
	for _, a := range roles {
		for _, b := range roles {
			if RoleWeight(a) < 0 || RoleWeight(b) < 0 {
				t.Fatal("negative")
			}
		}
	}
}
