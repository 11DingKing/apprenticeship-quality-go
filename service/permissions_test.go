package service

import (
	"testing"

	"github.com/11DingKing/apprenticeship-quality-go/domain"
)

func TestRequireSafetyReporter(t *testing.T) {
	cases := []struct {
		role domain.Role
		ok   bool
	}{
		{domain.RoleSafety, true},
		{domain.RoleAdmin, true},
		{domain.RoleTeacher, false},
		{domain.RoleMentor, false},
		{domain.RoleStudent, false},
	}
	for _, c := range cases {
		e := RequireSafetyReporter(c.role)
		if (e == nil) != c.ok {
			t.Fatalf("role %s: got allowed=%v want %v (%v)", c.role, e == nil, c.ok, e)
		}
	}
}
