package lib

import (
	"testing"

	"github.com/lariv-in/lariv/core"
	dashboard "github.com/lariv-in/lariv/plugins/dashboard/lib"
	common "github.com/lariv-in/lariv/plugins/school_common/lib"
	usersLib "github.com/lariv-in/lariv/plugins/users/lib"
)

func TestRoleConstantsRegistered(t *testing.T) {
	app := &core.App{}
	if err := usersLib.InstallRoleCatalog(app); err != nil {
		t.Fatal(err)
	}
	app.SetItem(&map[string]any{}, "dashboard", "apps")
	if err := usersLib.RegisterRole(app, usersLib.Role{Name: common.RolePrincipal, Title: "Principal", IsSuperuser: true}); err != nil {
		t.Fatal(err)
	}
	if !usersLib.IsSuperuser(app, common.RolePrincipal) {
		t.Fatal("expected principal to be superuser")
	}
	_ = dashboard.AppTile{}
}
