package lib

import (
	"github.com/google/uuid"
	"github.com/lariv-in/lariv/core"
	commandslib "github.com/lariv-in/lariv/plugins/commands/lib"
	migrationlib "github.com/lariv-in/lariv/plugins/migration/lib"
	pgdblib "github.com/lariv-in/lariv/plugins/pgdb/lib"
	userslib "github.com/lariv-in/lariv/plugins/users/lib"
)

var RegisterPhaseMeta = core.PhaseMeta{
	Name:        "lariv.school_seed.register",
	Version:     "v0.0.1",
	Fingerprint: uuid.MustParse("5c6d7e8f-9a0b-41c2-934e-5f6a7b8c9d0e"),
	Url:         "https://github.com/lariv-in/lariv/plugins/school_seed",
}

func GetPlugin() core.Plugin {
	return core.Plugin{
		Name:        "lariv.school_seed",
		Version:     "v0.0.1",
		Fingerprint: uuid.MustParse("6d7e8f9a-0b1c-42d3-a45f-6a7b8c9d0e1f"),
		Url:         "https://github.com/lariv-in/lariv/plugins/school_seed",
		Dependencies: []core.PluginMeta{
			meta("lariv.commands", "ca7b6fc1-8851-4afb-adb1-90b76a3ac672", "https://github.com/lariv-in/lariv/plugins/commands"),
			meta("lariv.pgdb", "cd31135f-df64-4153-bdba-e6b7046de967", "https://github.com/lariv-in/lariv/plugins/pgdb"),
			meta("lariv.migration", "4cbeb23e-f98f-4e8c-9452-d5fdb8062881", "https://github.com/lariv-in/lariv/plugins/migration"),
			meta("lariv.users", "7edd2810-b778-4441-84b1-d25c3b25ea47", "https://github.com/lariv-in/lariv/plugins/users"),
		},
		Register: []core.Phase{{
			PhaseInterface: RegisterPhase{},
			PhaseMeta:      RegisterPhaseMeta,
			Dependencies: []core.PhaseMeta{
				commandslib.ProvideCommandsPhaseMeta,
				pgdblib.ProvidePgDBPhaseMeta,
				migrationlib.ProvideMigrationPhaseMeta,
				userslib.RegisterPhaseMeta,
			},
		}},
	}
}

type RegisterPhase struct{}

func (RegisterPhase) Begin(app *core.App) error { return installCommand(app) }
func (RegisterPhase) End(_ *core.App) error     { return nil }

func meta(name, fp, url string) core.PluginMeta {
	return core.PluginMeta{Name: name, Version: "v0.0.1", Fingerprint: uuid.MustParse(fp), Url: url}
}
