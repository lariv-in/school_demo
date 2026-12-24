package lib

import "github.com/lariv-in/lariv/core"

// RegisterPhase installs migrations, routes, fragments, allowlists, bus services, and dashboard tile.
type RegisterPhase struct{}

func (RegisterPhase) Begin(app *core.App) error {
	return Install(app)
}

func (RegisterPhase) End(_ *core.App) error {
	return nil
}
