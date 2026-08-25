package domain

func CanPlacementTransition(from, to PlacementStatus) bool {
	switch from {
	case PlacementDraft:
		return to == PlacementSigned
	case PlacementSigned:
		return to == PlacementTraining || to == PlacementTerminated
	case PlacementTraining:
		return to == PlacementActive || to == PlacementTerminated
	case PlacementActive:
		return to == PlacementCompleted || to == PlacementTerminated
	case PlacementCompleted, PlacementTerminated:
		return false
	}
	return false
}
func RequiresEvidence(status EvidenceStatus) bool { return status == EvidenceSubmitted }
func CanReview(role Role) bool                    { return role == RoleTeacher || role == RoleMentor || role == RoleAdmin }
