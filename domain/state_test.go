package domain

import "testing"

func TestPlacementTransitions(t *testing.T) {
	cases := []struct {
		from, to PlacementStatus
		ok       bool
	}{{PlacementDraft, PlacementSigned, true}, {PlacementSigned, PlacementTraining, true}, {PlacementTraining, PlacementActive, true}, {PlacementActive, PlacementCompleted, true}, {PlacementCompleted, PlacementActive, false}, {PlacementDraft, PlacementActive, false}, {PlacementTerminated, PlacementCompleted, false}}
	for _, c := range cases {
		if CanPlacementTransition(c.from, c.to) != c.ok {
			t.Fatalf("transition %s -> %s", c.from, c.to)
		}
	}
}
func TestRolesAndEvidence(t *testing.T) {
	if !CanReview(RoleTeacher) || !CanReview(RoleMentor) || CanReview(RoleStudent) {
		t.Fatal("role policy")
	}
	if !RequiresEvidence(EvidenceSubmitted) || RequiresEvidence(EvidenceAccepted) {
		t.Fatal("evidence policy")
	}
}
