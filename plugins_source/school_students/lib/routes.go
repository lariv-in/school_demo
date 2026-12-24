package lib

import (
	"fmt"
	"net/http"

	"github.com/lariv-in/lariv/core"
	httplib "github.com/lariv-in/lariv/plugins/http_server/lib"
	common "github.com/lariv-in/lariv/plugins/school_common/lib"
	usersLib "github.com/lariv-in/lariv/plugins/users/lib"
)

const routeOwner = "school_students"

const (
	nameDashboard     = "dashboard"
	nameList          = "list"
	nameListQuery     = "list_query"
	nameExportCSV     = "export_csv"
	nameNew           = "new"
	nameCreate        = "create"
	nameDetail        = "detail"
	nameEdit          = "edit"
	nameUpdate        = "update"
	nameDeleteConfirm = "delete_confirm"
	nameDelete        = "delete"
)

type handlerFunc func(app *core.App, w http.ResponseWriter, r *http.Request)

type routeSpec struct {
	name   string
	method string
	path   string
	allow  string
	handle handlerFunc
}

func routeSpecs() []routeSpec {
	get, post, put, del, qry := httplib.MethodGet, httplib.MethodPost, httplib.MethodPut, httplib.MethodDelete, httplib.MethodQuery
	const p = "/dashboard/school/students"
	return []routeSpec{
		{nameDashboard, get, p, AllowView, studentsDashboard},
		{nameList, get, p + "/list", AllowView, studentsList},
		{nameListQuery, qry, p + "/list", AllowView, studentsList},
		{nameExportCSV, get, p + "/export.csv", AllowView, studentsExportCSV},
		{nameNew, get, p + "/new", AllowManage, studentsNew},
		{nameCreate, post, p, AllowManage, studentsCreate},
		{nameDetail, get, p + "/{id}", AllowView, studentDetail},
		{nameEdit, get, p + "/{id}/edit", AllowManage, studentEdit},
		{nameUpdate, put, p + "/{id}", AllowManage, studentUpdate},
		{nameDeleteConfirm, get, p + "/{id}/delete", AllowManage, studentDeleteConfirm},
		{nameDelete, del, p + "/{id}", AllowManage, studentDelete},
	}
}

func installRoutes(app *core.App) error {
	for _, spec := range routeSpecs() {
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
			return nil, fmt.Errorf("users guard \"auth\" not found in the app bus")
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
