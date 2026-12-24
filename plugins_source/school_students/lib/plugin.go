package lib

import (
	"github.com/google/uuid"
	"github.com/lariv-in/lariv/core"
	dashboardlib "github.com/lariv-in/lariv/plugins/dashboard/lib"
	filesystemlib "github.com/lariv-in/lariv/plugins/filesystem/lib"
	httpserverlib "github.com/lariv-in/lariv/plugins/http_server/lib"
	migrationlib "github.com/lariv-in/lariv/plugins/migration/lib"
	pgdblib "github.com/lariv-in/lariv/plugins/pgdb/lib"
	academicslib "github.com/lariv-in/lariv/plugins/school_academics/lib"
	transactingpartylib "github.com/lariv-in/lariv/plugins/transacting_party/lib"
	userslib "github.com/lariv-in/lariv/plugins/users/lib"
	webcomponentslib "github.com/lariv-in/lariv/plugins/web_components/lib"
)

var (
	ProvidePhaseMeta = core.PhaseMeta{
		Name:        "lariv.school_students.provide",
		Version:     "v0.0.1",
		Fingerprint: uuid.MustParse("6f7a8b9c-0d1e-42f3-8a4b-6c7d8e9f0a1b"),
		Url:         "https://github.com/lariv-in/lariv/plugins/school_students",
	}
	RegisterPhaseMeta = core.PhaseMeta{
		Name:        "lariv.school_students.register",
		Version:     "v0.0.1",
		Fingerprint: uuid.MustParse("7a8b9c0d-1e2f-43a4-9b5c-7d8e9f0a1b2c"),
		Url:         "https://github.com/lariv-in/lariv/plugins/school_students",
	}
)

func GetPlugin() core.Plugin {
	return core.Plugin{
		Name:        "lariv.school_students",
		Version:     "v0.0.1",
		Fingerprint: uuid.MustParse("8b9c0d1e-2f3a-44b5-ac6d-8e9f0a1b2c3d"),
		Url:         "https://github.com/lariv-in/lariv/plugins/school_students",
		Dependencies: []core.PluginMeta{
			meta("lariv.html_template", "69594f49-91ea-45f2-8a28-a11051d81810", "https://github.com/lariv-in/lariv/plugins/html_template"),
			meta("lariv.pgdb", "cd31135f-df64-4153-bdba-e6b7046de967", "https://github.com/lariv-in/lariv/plugins/pgdb"),
			meta("lariv.migration", "4cbeb23e-f98f-4e8c-9452-d5fdb8062881", "https://github.com/lariv-in/lariv/plugins/migration"),
			meta("lariv.http_server", "13d02b15-5b90-45f4-9530-8531cd408486", "https://github.com/lariv-in/lariv/plugins/http_server"),
			meta("lariv.web_components", "d9e07f18-cbd7-4018-88a7-45b66b7ff49c", "https://github.com/lariv-in/lariv/plugins/web_components"),
			meta("lariv.users", "7edd2810-b778-4441-84b1-d25c3b25ea47", "https://github.com/lariv-in/lariv/plugins/users"),
			meta("lariv.filesystem", "9d9d86f2-a618-42a3-a86a-f21c0d409fcb", "https://github.com/lariv-in/lariv/plugins/filesystem"),
			meta("lariv.dashboard", "cd33d91e-9170-4796-9cd0-7f71a9b6dd3e", "https://github.com/lariv-in/lariv/plugins/dashboard"),
			meta("lariv.transacting_party", "7c277483-50aa-40cd-86ec-12a56c829a91", "https://github.com/lariv-in/lariv/plugins/transacting_party"),
			meta("lariv.school_common", "c3e7a102-8b4f-4d91-a6e2-1f0d9c8b7a61", "https://github.com/lariv-in/lariv/plugins/school_common"),
			meta("lariv.school_academics", "5e6f7a8b-9c0d-41e2-bf3a-5b6c7d8e9f0a", "https://github.com/lariv-in/lariv/plugins/school_academics"),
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
				transactingpartylib.RegisterPhaseMeta,
				academicslib.ProvidePhaseMeta,
				academicslib.RegisterPhaseMeta,
			},
		}},
	}
}

func meta(name, fp, url string) core.PluginMeta {
	return core.PluginMeta{Name: name, Version: "v0.0.1", Fingerprint: uuid.MustParse(fp), Url: url}
}
