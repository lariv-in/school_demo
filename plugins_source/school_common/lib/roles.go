package lib

import usersLib "github.com/lariv-in/lariv/plugins/users/lib"

// Role slugs used across the Aravalli Public School demo deployment.
const (
	RolePrincipal   = "principal"
	RoleSchoolAdmin = "school_admin"
	RoleAccountant  = "accountant"
	RoleTeacher     = "teacher"
	RoleAdmissions  = "admissions"
	RoleLibrarian   = "librarian"
	RoleStudent     = "student"
	RoleParent      = "parent"
)

// IsAdmin reports whether the actor has school-wide administrative privileges.
func IsAdmin(role string, superuser bool) bool {
	return superuser || role == RolePrincipal || role == RoleSchoolAdmin || role == usersLib.RoleAdmin
}

// IsStaff reports whether the actor is a school staff member (non-student, non-parent).
func IsStaff(role string, superuser bool) bool {
	if IsAdmin(role, superuser) {
		return true
	}
	switch role {
	case RoleAccountant, RoleTeacher, RoleAdmissions, RoleLibrarian:
		return true
	default:
		return false
	}
}

// IsTeacher reports whether the actor holds the teacher role.
func IsTeacher(role string) bool {
	return role == RoleTeacher
}

// IsStudentOrParent reports whether the actor is scoped to self/child portal access.
func IsStudentOrParent(role string) bool {
	return role == RoleStudent || role == RoleParent
}

// ValidationError signals invalid user input (mapped to HTTP 422).
type ValidationError struct {
	Message string
}

func (e ValidationError) Error() string { return e.Message }

// NotFoundError signals a missing or inaccessible record (mapped to HTTP 404).
type NotFoundError struct {
	Message string
}

func (e NotFoundError) Error() string { return e.Message }

// ForbiddenError signals insufficient role or ownership (mapped to HTTP 403).
type ForbiddenError struct {
	Message string
}

func (e ForbiddenError) Error() string { return e.Message }
