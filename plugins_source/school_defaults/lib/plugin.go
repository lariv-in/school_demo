package lib

import (
	"github.com/google/uuid"
	"github.com/lariv-in/lariv/core"
	documentslib "github.com/lariv-in/lariv/plugins/documents/lib"
	hridcardslib "github.com/lariv-in/lariv/plugins/hr_id_cards/lib"
	larivgrapejslib "github.com/lariv-in/lariv/plugins/lariv_grapejs/lib"
)

var ProvidePhaseMeta = core.PhaseMeta{
	Name:        "lariv.school_defaults.provide",
	Version:     "v0.0.1",
	Fingerprint: uuid.MustParse("1a2b3c4d-5e6f-47a8-9b0c-1d2e3f4a5b6c"),
	Url:         "https://github.com/lariv-in/lariv/plugins/school_defaults",
}

func GetPlugin() core.Plugin {
	return core.Plugin{
		Name:        "lariv.school_defaults",
		Version:     "v0.0.1",
		Fingerprint: uuid.MustParse("2b3c4d5e-6f7a-48b9-8c0d-2e3f4a5b6c7d"),
		Url:         "https://github.com/lariv-in/lariv/plugins/school_defaults",
		Dependencies: []core.PluginMeta{
			meta("lariv.documents", "ab608158-26ad-4680-9dbb-5bccc047e373", "https://github.com/lariv-in/lariv/plugins/documents"),
			meta("lariv.hr_id_cards", "4c9b2e8e-6f4a-4e2c-9a1e-8c7b6d5e4f3a", "https://github.com/lariv-in/lariv/plugins/hr_id_cards"),
			meta("lariv.grapejs", "c845cd35-9e6c-4dcd-8569-1cf1f0730495", "https://github.com/lariv-in/lariv/plugins/lariv_grapejs"),
		},
		Provide: []core.Phase{
			{
				PhaseInterface: ProvidePhase{},
				PhaseMeta:      ProvidePhaseMeta,
				Dependencies: []core.PhaseMeta{
					documentslib.ProvidePhaseMeta,
					hridcardslib.ProvidePhaseMeta,
					larivgrapejslib.ProvideGrapeJSPhaseMeta,
				},
			},
		},
	}
}

func meta(name, fingerprint, url string) core.PluginMeta {
	return core.PluginMeta{
		Name:        name,
		Version:     "v0.0.1",
		Fingerprint: uuid.MustParse(fingerprint),
		Url:         url,
	}
}
