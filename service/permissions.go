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
	if err := Require(role, domain.RoleTeacher, domain.RoleAdmin); err != nil {
		return err
	}
	return nil
}
func RequireMentor(role domain.Role) error {
	return Require(role, domain.RoleMentor, domain.RoleTeacher, domain.RoleAdmin)
}
