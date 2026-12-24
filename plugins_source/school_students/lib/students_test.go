package lib

import (
	"testing"

	common "github.com/lariv-in/lariv/plugins/school_common/lib"
	usersLib "github.com/lariv-in/lariv/plugins/users/lib"
)

func TestScopeWhere(t *testing.T) {
	add := func(any) string { return "$1" }
	if got := scopeWhere(usersLib.Actor{UserID: 1, Role: common.RolePrincipal, Superuser: true}, add); got != "" {
		t.Fatalf("expected unrestricted scope for principal, got %q", got)
	}
	if got := scopeWhere(usersLib.Actor{UserID: 2, Role: common.RoleSchoolAdmin}, add); got != "" {
		t.Fatalf("expected unrestricted scope for school_admin, got %q", got)
	}
	if got := scopeWhere(usersLib.Actor{UserID: 3, Role: common.RoleStudent}, add); got != "s.user_id = $1" {
		t.Fatalf("unexpected student scope: %q", got)
	}
	if got := scopeWhere(usersLib.Actor{UserID: 4, Role: common.RoleParent}, add); got != "s.parent_user_id = $1" {
		t.Fatalf("unexpected parent scope: %q", got)
	}
	if got := scopeWhere(usersLib.Actor{UserID: 5, Role: "unknown"}, add); got != "1 = 0" {
		t.Fatalf("unexpected unknown scope: %q", got)
	}
}
