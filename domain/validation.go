package domain

import (
	"fmt"
	"strings"
	"time"
)

func ValidateUser(u User) error {
	if strings.TrimSpace(u.Username) == "" {
		return fmt.Errorf("username required")
	}
	if len(u.PasswordHash) < 8 {
		return fmt.Errorf("password hash too short")
	}
	switch u.Role {
	case RoleStudent, RoleTeacher, RoleMentor, RoleSafety, RoleAdmin:
	default:
		return fmt.Errorf("unknown role")
	}
	return nil
}
func ValidatePosition(p Position) error {
	if p.CompanyID <= 0 {
		return fmt.Errorf("company required")
	}
	if strings.TrimSpace(p.Title) == "" {
		return fmt.Errorf("title required")
	}
	if p.Capacity <= 0 {
		return fmt.Errorf("capacity must be positive")
	}
	return nil
}
func ValidatePlacement(p Placement) error {
	if p.StudentID <= 0 || p.PositionID <= 0 {
		return fmt.Errorf("references required")
	}
	if p.AgreementRef == "" {
		return fmt.Errorf("agreement required")
	}
	if p.StartDate.IsZero() {
		return fmt.Errorf("start date required")
	}
	return nil
}
func ValidateEvidence(e Evidence) error {
	if e.PlacementID <= 0 || e.SubmittedBy <= 0 {
		return fmt.Errorf("references required")
	}
	if strings.TrimSpace(e.Kind) == "" || strings.TrimSpace(e.Summary) == "" {
		return fmt.Errorf("content required")
	}
	return nil
}
func WithinWindow(now, start, end time.Time) bool { return !now.Before(start) && !now.After(end) }
