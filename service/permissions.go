package service

import (
	"fmt"
	"github.com/11DingKing/apprenticeship-quality-go/domain"
)

func Require(role domain.Role, allowed ...domain.Role) error {
	for _, v := range allowed {
		if role == v {
			return nil
		}
	}
	return fmt.Errorf("%w: role %s", domain.ErrForbidden, role)
}
func RequireTeacher(role domain.Role) error {
	return Require(role, domain.RoleTeacher, domain.RoleAdmin)
}
func RequireSafety(role domain.Role) error { return Require(role, domain.RoleSafety, domain.RoleAdmin) }

func RequireSafetyReporter(role domain.Role) error {
	// Safety events (injury/hazard reports) must be filed by safety
	// management staff. Teaching roles are not permitted to submit them,
	// so the gate mirrors RequireSafety rather than RequireTeacher.
	return RequireSafety(role)
}
func RequireMentor(role domain.Role) error {
	return Require(role, domain.RoleMentor, domain.RoleTeacher, domain.RoleAdmin)
}
