package lib

import (
	_ "embed"
	"encoding/base64"
	"strings"

	"github.com/lariv-in/lariv/core"
	documentslib "github.com/lariv-in/lariv/plugins/documents/lib"
	hridcardslib "github.com/lariv-in/lariv/plugins/hr_id_cards/lib"
	grapejs "github.com/lariv-in/lariv/plugins/lariv_grapejs/lib"
)

const (
	schoolLogoName     = "school-logo.png"
	schoolThemeFonts   = "https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&family=Poppins:wght@500;600;700&display=swap"
	schoolThemeKey     = "p_website.school"
	schoolThemeLabel   = "Aravalli Public School"
)

//go:embed templates/id_card.typ.tmpl
var schoolIDCardTemplate string

//go:embed templates/document.html.tmpl
var schoolDocumentTemplate string

//go:embed templates/school-logo.png
var schoolLogoPNG []byte

//go:embed assets/grapesjs_school_theme.css
var schoolThemeCSS string

//go:embed assets/grapesjs_school_theme.js
var schoolThemeJS string

// ProvidePhase registers Aravalli Public School default templates, emblem asset, and website theme.
type ProvidePhase struct{}

func (ProvidePhase) Begin(app *core.App) error {
	InstallDefaults(app)
	return nil
}

func (ProvidePhase) End(_ *core.App) error {
	return nil
}

// LogoDataURI returns the embedded Aravalli Public School emblem as a base64 PNG data URI.
func LogoDataURI() string {
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(schoolLogoPNG)
}

// InstallDefaults installs the school ID card template, letterhead HTML template, and GrapeJS theme.
func InstallDefaults(app *core.App) {
	hridcardslib.SetDefaultCardTemplate(app, schoolIDCardTemplate)
	hridcardslib.AddDefaultCardAsset(app, schoolLogoName, schoolLogoPNG)

	documentslib.SetDefaultHTMLTemplate(app, strings.ReplaceAll(schoolDocumentTemplate, "__SCHOOL_LOGO_DATA_URI__", LogoDataURI()))

	grapejs.RegisterTheme(app, schoolThemeKey, grapejs.Theme{
		Label:       schoolThemeLabel,
		Stylesheets: []string{schoolThemeFonts},
		CSS:         strings.TrimSpace(schoolThemeCSS),
		JS:          strings.TrimSpace(schoolThemeJS),
	})
}
