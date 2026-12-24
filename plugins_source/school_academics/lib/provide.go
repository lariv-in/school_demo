package lib

import "github.com/lariv-in/lariv/core"

// ProvidePhase seeds extension maps owned by school_academics.
type ProvidePhase struct{}

func (ProvidePhase) Begin(app *core.App) error {
	SeedExtensions(app)
	return nil
}

func (ProvidePhase) End(app *core.App) error {
	_, _ = app.PopItem[any](busNamespace)
	return nil
}
