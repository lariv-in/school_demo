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
	app.SetItem(currentSemesterService(app), busNamespace, "services", "current_semester")
	app.SetItem(listBatchesService(app), busNamespace, "services", "list_batches")
	app.SetItem(getBatchService(app), busNamespace, "services", "get_batch")
	app.SetItem(listBatchCoursesService(app), busNamespace, "services", "list_batch_courses")
	return installAppTile(app)
}
