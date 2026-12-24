package lib

import (
	"github.com/google/uuid"
	"github.com/lariv-in/lariv/core"
	dashboardlib "github.com/lariv-in/lariv/plugins/dashboard/lib"
	filesystemlib "github.com/lariv-in/lariv/plugins/filesystem/lib"
	httpserverlib "github.com/lariv-in/lariv/plugins/http_server/lib"
	migrationlib "github.com/lariv-in/lariv/plugins/migration/lib"
	pgdblib "github.com/lariv-in/lariv/plugins/pgdb/lib"
	userslib "github.com/lariv-in/lariv/plugins/users/lib"
	webcomponentslib "github.com/lariv-in/lariv/plugins/web_components/lib"
)

var (
	ProvidePhaseMeta = core.PhaseMeta{
		Name:        "lariv.school_academics.provide",
		Version:     "v0.0.1",
		Fingerprint: uuid.MustParse("3c4d5e6f-7a8b-49c0-9d1e-3f4a5b6c7d8e"),
		Url:         "https://github.com/lariv-in/lariv/plugins/school_academics",
	}
	RegisterPhaseMeta = core.PhaseMeta{
		Name:        "lariv.school_academics.register",
		Version:     "v0.0.1",
		Fingerprint: uuid.MustParse("4d5e6f7a-8b9c-40d1-ae2f-4a5b6c7d8e9f"),
		Url:         "https://github.com/lariv-in/lariv/plugins/school_academics",
	}
)

func GetPlugin() core.Plugin {
	return core.Plugin{
		Name:        "lariv.school_academics",
		Version:     "v0.0.1",
		Fingerprint: uuid.MustParse("5e6f7a8b-9c0d-41e2-bf3a-5b6c7d8e9f0a"),
		Url:         "https://github.com/lariv-in/lariv/plugins/school_academics",
		Dependencies: []core.PluginMeta{
			meta("lariv.html_template", "69594f49-91ea-45f2-8a28-a11051d81810", "https://github.com/lariv-in/lariv/plugins/html_template"),
			meta("lariv.pgdb", "cd31135f-df64-4153-bdba-e6b7046de967", "https://github.com/lariv-in/lariv/plugins/pgdb"),
			meta("lariv.migration", "4cbeb23e-f98f-4e8c-9452-d5fdb8062881", "https://github.com/lariv-in/lariv/plugins/migration"),
			meta("lariv.http_server", "13d02b15-5b90-45f4-9530-8531cd408486", "https://github.com/lariv-in/lariv/plugins/http_server"),
			meta("lariv.web_components", "d9e07f18-cbd7-4018-88a7-45b66b7ff49c", "https://github.com/lariv-in/lariv/plugins/web_components"),
			meta("lariv.users", "7edd2810-b778-4441-84b1-d25c3b25ea47", "https://github.com/lariv-in/lariv/plugins/users"),
			meta("lariv.filesystem", "9d9d86f2-a618-42a3-a86a-f21c0d409fcb", "https://github.com/lariv-in/lariv/plugins/filesystem"),
			meta("lariv.dashboard", "cd33d91e-9170-4796-9cd0-7f71a9b6dd3e", "https://github.com/lariv-in/lariv/plugins/dashboard"),
			meta("lariv.school_common", "c3e7a102-8b4f-4d91-a6e2-1f0d9c8b7a61", "https://github.com/lariv-in/lariv/plugins/school_common"),
		},
		Provide: []core.Phase{{
			PhaseInterface: ProvidePhase{},
			PhaseMeta:      ProvidePhaseMeta,
		}},
		Register: []core.Phase{{
			PhaseInterface: RegisterPhase{},
			PhaseMeta:      RegisterPhaseMeta,
			Dependencies: []core.PhaseMeta{
				ProvidePhaseMeta,
				pgdblib.ProvidePgDBPhaseMeta,
				pgdblib.RegisterPgDBConfigPhaseMeta,
				migrationlib.ProvideMigrationPhaseMeta,
				httpserverlib.ProvideRoutesPhaseMeta,
				httpserverlib.ProvideHTMLFragsPhaseMeta,
				webcomponentslib.ProvideWebComponentsPhaseMeta,
				webcomponentslib.RegisterWebComponentsRoutePhaseMeta,
				userslib.RegisterPhaseMeta,
				filesystemlib.RegisterPhaseMeta,
				dashboardlib.ProvideAppsPhaseMeta,
				dashboardlib.RegisterPhaseMeta,
			},
		}},
	}
}

func meta(name, fp, url string) core.PluginMeta {
	return core.PluginMeta{
		Name:        name,
		Version:     "v0.0.1",
		Fingerprint: uuid.MustParse(fp),
		Url:         url,
	}
}
