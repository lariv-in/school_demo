package lib

import (
	"errors"

	"github.com/lariv-in/lariv/core"
	dashboard "github.com/lariv-in/lariv/plugins/dashboard/lib"
	httplib "github.com/lariv-in/lariv/plugins/http_server/lib"
)

func installAppTile(app *core.App) error {
	apps, ok := app.GetItem[*map[string]any]("dashboard", "apps")
	if !ok || apps == nil {
		return errors.New("dashboard apps not found in the app bus")
	}
	key, err := httplib.Key(app, routeOwner, nameDashboard)
	if err != nil {
		return err
	}
	app.SetItem(dashboard.AppTile{
		Key:         DashboardAppKey,
		VerboseName: "Students",
		Route:       key,
		Icon:        "users-group",
		Type:        dashboard.PluginTypeApp,
	}, "dashboard", "apps", DashboardAppKey)
	return nil
}
