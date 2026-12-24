package lib

import (
	"github.com/lariv-in/lariv/core"
	usersLib "github.com/lariv-in/lariv/plugins/users/lib"
)

func Install(app *core.App) error {
	if err := installMigration(app); err != nil {
		return err
	}
	if err := usersLib.SetAllowlist(app, AllowView, nil); err != nil {
		return err
	}
	if err := usersLib.SetAllowlist(app, AllowManage, nil); err != nil {
		return err
	}
	if err := installRoutes(app); err != nil {
		return err
	}
	if err := installFragments(app); err != nil {
		return err
	}
	app.SetItem(getStudentService(app), busNamespace, "services", "get_student")
	app.SetItem(listByBatchService(app), busNamespace, "services", "list_by_batch")
	return installAppTile(app)
}
