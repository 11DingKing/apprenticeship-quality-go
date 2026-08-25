package domain

func CanSubmit(role Role, status PlacementStatus) bool {
	if role == RoleStudent {
		return status == PlacementActive
	}
	return role == RoleTeacher || role == RoleMentor
}
func CanReportSafety(role Role) bool {
	return role == RoleStudent || role == RoleMentor || role == RoleSafety || role == RoleAdmin
}
func CanAward(role Role) bool            { return role == RoleTeacher || role == RoleAdmin }
func VisibleConfidential(role Role) bool { return role == RoleSafety || role == RoleAdmin }
func RoleWeight(role Role) int {
	switch role {
	case RoleAdmin:
		return 5
	case RoleSafety:
		return 4
	case RoleTeacher:
		return 3
	case RoleMentor:
		return 2
	case RoleStudent:
		return 1
	}
	return 0
}
func HigherPrivilege(a, b Role) bool { return RoleWeight(a) >= RoleWeight(b) }
