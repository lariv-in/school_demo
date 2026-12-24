package lib

import (
	"testing"

	"github.com/lariv-in/lariv/core"
	hridcardslib "github.com/lariv-in/lariv/plugins/hr_id_cards/lib"
	grapejs "github.com/lariv-in/lariv/plugins/lariv_grapejs/lib"
)

func TestInstallDefaults(t *testing.T) {
	app := &core.App{}
	app.SetItem(&map[string]any{}, grapejs.BusNamespace, grapejs.ThemesKey)
	InstallDefaults(app)

	if tmpl := hridcardslib.DefaultCardTemplate(app); tmpl == "" {
		t.Fatal("expected default ID card template")
	}
	if assets := hridcardslib.DefaultCardAssets(app); len(assets[schoolLogoName]) == 0 {
		t.Fatal("expected embedded school logo asset")
	}
	if docTmpl, ok := app.GetItem[string]("documents", "default_html_template"); !ok || docTmpl == "" {
		t.Fatal("expected default document HTML template")
	}
	themes, ok := app.GetItem[*map[string]any](grapejs.BusNamespace, grapejs.ThemesKey)
	if !ok || themes == nil {
		t.Fatal("expected themes map")
	}
	if _, exists := (*themes)[schoolThemeKey]; !exists {
		t.Fatalf("expected theme %q to be registered", schoolThemeKey)
	}
}
