package lib

import (
	"github.com/google/uuid"
	"github.com/lariv-in/lariv/core"
	dashboardlib "github.com/lariv-in/lariv/plugins/dashboard/lib"
	httpserverlib "github.com/lariv-in/lariv/plugins/http_server/lib"
	migrationlib "github.com/lariv-in/lariv/plugins/migration/lib"
	pgdblib "github.com/lariv-in/lariv/plugins/pgdb/lib"
	academicslib "github.com/lariv-in/lariv/plugins/school_academics/lib"
	attendancelib "github.com/lariv-in/lariv/plugins/school_attendance/lib"
	studentslib "github.com/lariv-in/lariv/plugins/school_students/lib"
	userslib "github.com/lariv-in/lariv/plugins/users/lib"
	webcomponentslib "github.com/lariv-in/lariv/plugins/web_components/lib"
)

var RegisterPhaseMeta = core.PhaseMeta{
	Name:        "lariv.school_exams.register",
	Version:     "v0.0.1",
	Fingerprint: uuid.MustParse("1e2f3a4b-5c6d-47e8-9f0a-1b2c3d4e5f6a"),
	Url:         "https://github.com/lariv-in/lariv/plugins/school_exams",
}

func GetPlugin() core.Plugin {
	return core.Plugin{
		Name:        "lariv.school_exams",
		Version:     "v0.0.1",
		Fingerprint: uuid.MustParse("2f3a4b5c-6d7e-48f9-a01b-2c3d4e5f6a7b"),
		Url:         "https://github.com/lariv-in/lariv/plugins/school_exams",
		Dependencies: []core.PluginMeta{
			meta("lariv.html_template", "69594f49-91ea-45f2-8a28-a11051d81810", "https://github.com/lariv-in/lariv/plugins/html_template"),
			meta("lariv.pgdb", "cd31135f-df64-4153-bdba-e6b7046de967", "https://github.com/lariv-in/lariv/plugins/pgdb"),
			meta("lariv.migration", "4cbeb23e-f98f-4e8c-9452-d5fdb8062881", "https://github.com/lariv-in/lariv/plugins/migration"),
			meta("lariv.http_server", "13d02b15-5b90-45f4-9530-8531cd408486", "https://github.com/lariv-in/lariv/plugins/http_server"),
			meta("lariv.web_components", "d9e07f18-cbd7-4018-88a7-45b66b7ff49c", "https://github.com/lariv-in/lariv/plugins/web_components"),
			meta("lariv.users", "7edd2810-b778-4441-84b1-d25c3b25ea47", "https://github.com/lariv-in/lariv/plugins/users"),
			meta("lariv.dashboard", "cd33d91e-9170-4796-9cd0-7f71a9b6dd3e", "https://github.com/lariv-in/lariv/plugins/dashboard"),
			meta("lariv.school_common", "c3e7a102-8b4f-4d91-a6e2-1f0d9c8b7a61", "https://github.com/lariv-in/lariv/plugins/school_common"),
			meta("lariv.school_academics", "5e6f7a8b-9c0d-41e2-bf3a-5b6c7d8e9f0a", "https://github.com/lariv-in/lariv/plugins/school_academics"),
			meta("lariv.school_students", "8b9c0d1e-2f3a-44b5-ac6d-8e9f0a1b2c3d", "https://github.com/lariv-in/lariv/plugins/school_students"),
			meta("lariv.school_attendance", "0d1e2f3a-4b5c-46d7-8e9f-0a1b2c3d4e5f", "https://github.com/lariv-in/lariv/plugins/school_attendance"),
			meta("lariv.school_defaults", "2b3c4d5e-6f7a-48b9-8c0d-2e3f4a5b6c7d", "https://github.com/lariv-in/lariv/plugins/school_defaults"),
		},
		Register: []core.Phase{{
			PhaseInterface: RegisterPhase{},
			PhaseMeta:      RegisterPhaseMeta,
			Dependencies: []core.PhaseMeta{
				pgdblib.ProvidePgDBPhaseMeta,
				pgdblib.RegisterPgDBConfigPhaseMeta,
				migrationlib.ProvideMigrationPhaseMeta,
				httpserverlib.ProvideRoutesPhaseMeta,
				httpserverlib.ProvideHTMLFragsPhaseMeta,
				webcomponentslib.ProvideWebComponentsPhaseMeta,
				webcomponentslib.RegisterWebComponentsRoutePhaseMeta,
				userslib.RegisterPhaseMeta,
				dashboardlib.ProvideAppsPhaseMeta,
				dashboardlib.RegisterPhaseMeta,
				academicslib.ProvidePhaseMeta,
				academicslib.RegisterPhaseMeta,
				studentslib.ProvidePhaseMeta,
				studentslib.RegisterPhaseMeta,
				attendancelib.RegisterPhaseMeta,
			},
		}},
	}
}

func meta(name, fp, url string) core.PluginMeta {
	return core.PluginMeta{Name: name, Version: "v0.0.1", Fingerprint: uuid.MustParse(fp), Url: url}
}
