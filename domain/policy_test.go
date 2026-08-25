package domain

import "testing"

func TestPrivilegeOrdering(t *testing.T) {
	if !HigherPrivilege(RoleAdmin, RoleStudent) || HigherPrivilege(RoleStudent, RoleAdmin) {
		t.Fatal("privilege")
	}
	if RoleWeight(RoleMentor) <= RoleWeight(RoleStudent) {
		t.Fatal("weights")
	}
}
