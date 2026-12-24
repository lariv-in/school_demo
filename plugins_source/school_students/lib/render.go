package lib

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/a-h/templ"
	"github.com/lariv-in/lariv/core"
	httplib "github.com/lariv-in/lariv/plugins/http_server/lib"
	common "github.com/lariv-in/lariv/plugins/school_common/lib"
	"github.com/lariv-in/lariv/plugins/school_students/lib/fragments"
)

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

func renderPage(app *core.App, w http.ResponseWriter, r *http.Request, status int, page fragments.Page) {
	isPartial := httplib.IsPartial(r)
	name := fragments.FragDocument
	if httplib.IsNav(r) {
		name = fragments.FragNav
	} else if isPartial {
		name = fragments.FragBody
	}
	page.Modal = page.Modal && r.Method == http.MethodGet && isPartial
	req := r.WithContext(httplib.ContextWithApp(fragments.WithPage(r.Context(), page), app))
	if status == http.StatusOK {
		httplib.HTMLFragHandler(name).ServeHTTP(w, req)
		return
	}
	reg, err := httplib.FromApp(app)
	if err != nil {
		serverError(w, err)
		return
	}
	frag, ok := reg[name]
	if !ok || frag == nil {
		serverError(w, fmt.Errorf("fragment %q not registered", name))
		return
	}
	comp := frag.Render(app, req.Context())
	var buf bytes.Buffer
	if err := comp.Render(req.Context(), &buf); err != nil {
		serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}

func serverError(w http.ResponseWriter, err error) {
	log.Printf("school_students: %v", err)
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

func statusFor(err error) int {
	var v common.ValidationError
	if errors.As(err, &v) {
		return http.StatusUnprocessableEntity
	}
	var nf common.NotFoundError
	if errors.As(err, &nf) {
		return http.StatusNotFound
	}
	var fb common.ForbiddenError
	if errors.As(err, &fb) {
		return http.StatusForbidden
	}
	return http.StatusInternalServerError
}

func buildSidebar(app *core.App, activeKey string) templ.Component {
	items := []fragments.MenuEntry{
		{Title: "Dashboard", Href: routePath(app, nameDashboard), Active: activeKey == "dashboard"},
		{Title: "All Students", Href: routePath(app, nameList), Active: activeKey == "list"},
	}
	return fragments.Sidebar(fragments.SidebarView{
		Sections: []fragments.SidebarSection{{Title: "Students", Items: items}},
	})
}
