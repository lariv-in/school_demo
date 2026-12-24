package lib

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/lariv-in/lariv/core"
)

const (
	busNamespace    = "school_academics"
	AllowView       = "school_academics.view"
	AllowManage     = "school_academics.manage"
	DashboardAppKey = "school_academics"
)

// SemesterSummary is shared across plugins via bus services.
type SemesterSummary struct {
	ID        int64
	Name      string
	Code      string
	IsActive  bool
	IsCurrent bool
}

// BatchSummary is shared across plugins via bus services.
type BatchSummary struct {
	ID               int64
	SemesterID       int64
	SemesterName     string
	ProgramID        int64
	ProgramName      string
	Name             string
	Code             string
	Level            string
	DisplayName      string
	GradeLevel       int
	RoomNumber       string
	Capacity         int
	ClassTeacherID   int64
	ClassTeacherName string
}

// BatchCourseSummary is shared across plugins via bus services.
type BatchCourseSummary struct {
	ID          int64
	BatchID     int64
	CourseID    int64
	CourseCode  string
	CourseName  string
	MaxMarks    float64
	TeacherID   int64
	TeacherName string
}

type CurrentSemesterFunc = func(ctx context.Context) (SemesterSummary, bool, error)
type ListBatchesFunc = func(ctx context.Context) ([]BatchSummary, error)
type GetBatchFunc = func(ctx context.Context, id int64) (BatchSummary, bool, error)
type ListBatchCoursesFunc = func(ctx context.Context, batchID int64) ([]BatchCourseSummary, error)

// SidebarItem lets sibling school plugins add links to the Academics sidebar.
type SidebarItem struct {
	Key       string
	Order     uint16
	Title     string
	Href      func(app *core.App) string
	ActiveKey string
}

// SeedExtensions initializes extension maps owned by school_academics.
func SeedExtensions(app *core.App) {
	app.SetItem(&map[string]any{}, busNamespace, "sidebar_items")
}

// RegisterSidebarItem adds a link to the Academics sidebar menu.
func RegisterSidebarItem(app *core.App, item SidebarItem) {
	m, ok := app.GetItem[*map[string]any](busNamespace, "sidebar_items")
	if !ok || m == nil {
		return
	}
	(*m)[item.Key] = item
}

func sortedSidebarItems(app *core.App) []SidebarItem {
	m, ok := app.GetItem[*map[string]any](busNamespace, "sidebar_items")
	if !ok || m == nil {
		return nil
	}
	out := make([]SidebarItem, 0, len(*m))
	for _, v := range *m {
		if it, ok := v.(SidebarItem); ok && it.Href != nil {
			out = append(out, it)
		}
	}
	slices.SortFunc(out, func(a, b SidebarItem) int {
		return cmp.Or(cmp.Compare(a.Order, b.Order), strings.Compare(a.Key, b.Key))
	})
	return out
}

// SidebarLink is a rendered navigation entry.
type SidebarLink struct {
	Title  string
	Href   string
	Active bool
}

// BuildSidebarLinks builds the Academics sidebar links for the current page.
func BuildSidebarLinks(app *core.App, activeKey string) []SidebarLink {
	links := []SidebarLink{
		{Title: "Dashboard", Href: routePath(app, nameDashboard), Active: activeKey == "dashboard"},
		{Title: "Programs", Href: routePath(app, nameProgramsList), Active: activeKey == "programs"},
		{Title: "Semesters", Href: routePath(app, nameSemestersList), Active: activeKey == "semesters"},
		{Title: "Batches", Href: routePath(app, nameBatchesList), Active: activeKey == "batches"},
		{Title: "Courses", Href: routePath(app, nameCoursesList), Active: activeKey == "courses"},
		{Title: "Teachers", Href: routePath(app, nameTeachersList), Active: activeKey == "teachers"},
	}
	for _, it := range sortedSidebarItems(app) {
		if href := it.Href(app); href != "" {
			links = append(links, SidebarLink{
				Title:  it.Title,
				Href:   href,
				Active: activeKey != "" && activeKey == it.ActiveKey,
			})
		}
	}
	return links
}
