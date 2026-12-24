package lib

import (
	"context"
	"fmt"
	"net/http"

	"github.com/a-h/templ"
	"github.com/lariv-in/lariv/core"
	httplib "github.com/lariv-in/lariv/plugins/http_server/lib"
	"github.com/lariv-in/lariv/plugins/school_attendance/lib/fragments"
	common "github.com/lariv-in/lariv/plugins/school_common/lib"
	usersLib "github.com/lariv-in/lariv/plugins/users/lib"
)

const routeOwner = "school_attendance"

const (
	nameDashboard    = "dashboard"
	nameRegister     = "register"
	nameRegisterSave = "register_save"
	nameHistory      = "history"
	nameHistoryQuery = "history_query"
	nameExportCSV    = "export_csv"
)

type handlerFunc func(app *core.App, w http.ResponseWriter, r *http.Request)

func installRoutes(app *core.App) error {
	get, post, qry := httplib.MethodGet, httplib.MethodPost, httplib.MethodQuery
	const p = "/dashboard/school/attendance"
	specs := []struct {
		name, method, path, allow string
		handle                    handlerFunc
	}{
		{nameDashboard, get, p, AllowView, attendanceDashboard},
		{nameRegister, get, p + "/register", AllowMark, attendanceRegister},
		{nameRegisterSave, post, p + "/register", AllowMark, attendanceRegisterSave},
		{nameHistory, get, p + "/history", AllowView, attendanceHistory},
		{nameHistoryQuery, qry, p + "/history", AllowView, attendanceHistory},
		{nameExportCSV, get, p + "/export.csv", AllowView, attendanceExportCSV},
	}
	for _, spec := range specs {
		if _, err := httplib.Mount(app, routeOwner, spec.name, spec.method, spec.path, guardedHandler(spec.allow, spec.handle)); err != nil {
			return err
		}
		if (spec.method == http.MethodGet || spec.method == httplib.MethodQuery) && spec.name != nameExportCSV {
			if _, err := httplib.Mount(app, routeOwner, spec.name+"_partial", spec.method, httplib.PartialPath(spec.path), guardedHandler(spec.allow, spec.handle)); err != nil {
				return err
			}
		}
		if spec.method == http.MethodGet && spec.name != nameExportCSV {
			if _, err := httplib.Mount(app, routeOwner, spec.name+"_nav", spec.method, httplib.NavPath(spec.path), guardedHandler(spec.allow, spec.handle)); err != nil {
				return err
			}
		}
	}
	return nil
}

func guardedHandler(allow string, handle handlerFunc) func(*core.App) (http.Handler, error) {
	return func(a *core.App) (http.Handler, error) {
		guard, ok := a.GetItem[func(*core.App, http.Handler) http.Handler]("users", "guards", "auth")
		if !ok || guard == nil {
			return nil, fmt.Errorf("users guard \"auth\" not found")
		}
		inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			actor, ok := common.ActorFromBus(a, r.Context())
			if !ok {
				http.Error(w, "unauthenticated", http.StatusUnauthorized)
				return
			}
			if !actor.Superuser && !usersLib.Allowed(a, allow, actor.Role) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			handle(a, w, r)
		})
		return guard(a, inner), nil
	}
}

func routePath(app *core.App, name string, values ...string) string {
	return common.RoutePath(app, routeOwner, name, values...)
}

func installFragments(app *core.App) error {
	if err := httplib.Register(app, fragments.FragDocument, httplib.HTMLFragFunc(func(a *core.App, ctx context.Context) templ.Component {
		return fragments.Shell(a, ctx, fragments.PageFrom(ctx))
	})); err != nil {
		return err
	}
	if err := httplib.Register(app, fragments.FragNav, httplib.HTMLFragFunc(func(_ *core.App, ctx context.Context) templ.Component {
		return fragments.Nav(fragments.PageFrom(ctx))
	})); err != nil {
		return err
	}
	return httplib.Register(app, fragments.FragBody, httplib.HTMLFragFunc(func(_ *core.App, ctx context.Context) templ.Component {
		return fragments.Body(fragments.PageFrom(ctx))
	}))
}
