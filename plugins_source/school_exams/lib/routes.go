package lib

import (
	"context"
	"fmt"
	"net/http"

	"github.com/a-h/templ"
	"github.com/lariv-in/lariv/core"
	httplib "github.com/lariv-in/lariv/plugins/http_server/lib"
	common "github.com/lariv-in/lariv/plugins/school_common/lib"
	"github.com/lariv-in/lariv/plugins/school_exams/lib/fragments"
	usersLib "github.com/lariv-in/lariv/plugins/users/lib"
)

const routeOwner = "school_exams"

const (
	nameDashboard     = "dashboard"
	nameDashboardQry  = "dashboard_query"
	nameNew           = "new"
	nameCreate        = "create"
	nameDetail        = "detail"
	nameEdit          = "edit"
	nameUpdate        = "update"
	nameDeleteConfirm = "delete_confirm"
	nameDelete        = "delete"
	namePublish       = "publish"
	nameMarks         = "marks"
	nameMarksSave     = "marks_save"
	nameResults       = "results"
	nameResultsCSV    = "results_csv"
	nameReportCard    = "report_card"
)

type handlerFunc func(app *core.App, w http.ResponseWriter, r *http.Request)

func installRoutes(app *core.App) error {
	get, post, put, del, qry := httplib.MethodGet, httplib.MethodPost, httplib.MethodPut, httplib.MethodDelete, httplib.MethodQuery
	const p = "/dashboard/school/exams"
	specs := []struct {
		name, method, path, allow string
		handle                    handlerFunc
	}{
		{nameDashboard, get, p, AllowView, examsDashboard},
		{nameDashboardQry, qry, p, AllowView, examsDashboard},
		{nameNew, get, p + "/new", AllowManage, examsNew},
		{nameCreate, post, p, AllowManage, examsCreate},
		{nameDetail, get, p + "/{id}", AllowView, examDetail},
		{nameEdit, get, p + "/{id}/edit", AllowManage, examEdit},
		{nameUpdate, put, p + "/{id}", AllowManage, examUpdate},
		{nameDeleteConfirm, get, p + "/{id}/delete", AllowManage, examDeleteConfirm},
		{nameDelete, del, p + "/{id}", AllowManage, examDelete},
		{namePublish, post, p + "/{id}/publish", AllowManage, examPublish},
		{nameMarks, get, p + "/{id}/marks", AllowManage, examMarks},
		{nameMarksSave, post, p + "/{id}/marks", AllowManage, examMarksSave},
		{nameResults, get, p + "/{id}/results", AllowView, examResults},
		{nameResultsCSV, get, p + "/{id}/results.csv", AllowView, examResultsCSV},
		{nameReportCard, get, p + "/{id}/report-card/{student_id}", AllowView, examReportCard},
	}
	for _, spec := range specs {
		if _, err := httplib.Mount(app, routeOwner, spec.name, spec.method, spec.path, guardedHandler(spec.allow, spec.handle)); err != nil {
			return err
		}
		if (spec.method == http.MethodGet || spec.method == httplib.MethodQuery) && spec.name != nameReportCard && spec.name != nameResultsCSV {
			if _, err := httplib.Mount(app, routeOwner, spec.name+"_partial", spec.method, httplib.PartialPath(spec.path), guardedHandler(spec.allow, spec.handle)); err != nil {
				return err
			}
		}
		if spec.method == http.MethodGet && spec.name != nameReportCard && spec.name != nameResultsCSV {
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
