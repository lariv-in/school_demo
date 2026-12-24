// Package lib implements the lariv.school_common shared library plugin:
// role constants, typed domain errors, Indian currency/date formatting,
// CBSE grading helpers, and shared HTTP/bus/sort utilities.
package lib

import (
	"github.com/google/uuid"
	"github.com/lariv-in/lariv/core"
)

// GetPlugin returns the plugin metadata for lariv.school_common.
func GetPlugin() core.Plugin {
	return core.Plugin{
		Name:        "lariv.school_common",
		Version:     "v0.0.1",
		Fingerprint: uuid.MustParse("c3e7a102-8b4f-4d91-a6e2-1f0d9c8b7a61"),
		Url:         "https://github.com/lariv-in/lariv/plugins/school_common",
	}
}
