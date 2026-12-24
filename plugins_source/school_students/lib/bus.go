package lib

import (
	"cmp"
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/a-h/templ"
	"github.com/lariv-in/lariv/core"
	usersLib "github.com/lariv-in/lariv/plugins/users/lib"
)

const (
	busNamespace    = "school_students"
	AllowView       = "school_students.view"
	AllowManage     = "school_students.manage"
	DashboardAppKey = "school_students"
)

type StudentSummary struct {
	ID        int64
	StudentNo string
	RollNo    string
	FullName  string
	BatchID   int64
	BatchName string
	Status    string
}

type GetStudentFunc = func(ctx context.Context, id int64, actor usersLib.Actor) (StudentSummary, bool, error)
type ListByBatchFunc = func(ctx context.Context, batchID int64) ([]StudentSummary, error)

// RelatedSection attaches a panel (e.g. attendance summary or exam marks) to the Student Detail page.
type RelatedSection struct {
	Key   string
	Order uint16
	Load  func(ctx context.Context, r *http.Request, studentID int64, actor usersLib.Actor) templ.Component
}

func SeedExtensions(app *core.App) {
	app.SetItem(&map[string]any{}, busNamespace, "related_sections")
}

func RegisterRelatedSection(app *core.App, sec RelatedSection) {
	m, ok := app.GetItem[*map[string]any](busNamespace, "related_sections")
	if !ok || m == nil {
		return
	}
	(*m)[sec.Key] = sec
}

func sortedRelatedSections(app *core.App) []RelatedSection {
	m, ok := app.GetItem[*map[string]any](busNamespace, "related_sections")
	if !ok || m == nil {
		return nil
	}
	out := make([]RelatedSection, 0, len(*m))
	for _, v := range *m {
		if sec, ok := v.(RelatedSection); ok && sec.Load != nil {
			out = append(out, sec)
		}
	}
	slices.SortFunc(out, func(a, b RelatedSection) int {
		return cmp.Or(cmp.Compare(a.Order, b.Order), strings.Compare(a.Key, b.Key))
	})
	return out
}
