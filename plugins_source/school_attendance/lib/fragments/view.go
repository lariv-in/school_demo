package fragments

import (
	"context"

	"github.com/a-h/templ"
)

type pageKey struct{}

type Page struct {
	Title   string
	Crumbs  []Crumb
	Sidebar templ.Component
	Main    templ.Component
}

func WithPage(ctx context.Context, p Page) context.Context { return context.WithValue(ctx, pageKey{}, p) }
func PageFrom(ctx context.Context) Page                    { p, _ := ctx.Value(pageKey{}).(Page); return p }

type Crumb struct{ Label, Href string }
type MenuEntry struct {
	Title  string
	Href   string
	Active bool
}
type SidebarSection struct {
	Title string
	Items []MenuEntry
}
type SidebarView struct{ Sections []SidebarSection }
type SelectOption struct {
	Value    string
	Label    string
	Selected bool
}
type StatCard struct {
	Label  string
	Value  string
	Sub    string
	Accent string
}

type ChecklistCardView struct {
	BatchName   string
	Marked      bool
	Status      string
	StatusStyle string
	Summary     string
	Rate        string
	TakenBy     string
	BtnLabel    string
	Href        string
}
type TrendBarView struct {
	Label   string
	Percent string
	Height  string
	Color   string
}
type LowRowView struct {
	StudentName string
	BatchName   string
	Present     string
	Total       string
	Percent     string
	PercentNum  string
	WhatsAppURL string
	Href        string
}
type DashboardView struct {
	TodayLabel    string
	Stats         []StatCard
	Checklist     []ChecklistCardView
	Trend         []TrendBarView
	LowRows       []LowRowView
	CanMark       bool
	RegisterHref  string
	HistoryHref   string
	ExportHref    string
	IsPortal      bool
	StudentPanels []StudentSummaryView
}
type RegisterRowView struct {
	StudentID   string
	StudentNo   string
	RollNo      string
	FullName    string
	Initials    string
	AvatarColor string
	Status      string
	Note        string
}
type RegisterView struct {
	SelectAction string
	SaveAction   string
	BatchID      string
	BatchName    string
	Date         string
	DatePretty   string
	PrevHref     string
	TodayHref    string
	NextHref     string
	Saved        bool
	PresentCount string
	AbsentCount  string
	LateCount    string
	ExcusedCount string
	Remarks      string
	Batches      []SelectOption
	Rows         []RegisterRowView
}
type HistoryRowView struct {
	Date      string
	BatchName string
	TakenBy   string
	Present   string
	Absent    string
	Total     string
	Rate      string
	RateColor string
	Href      string
}
type HistoryView struct {
	Action     string
	ExportHref string
	FromDate   string
	ToDate     string
	Batches    []SelectOption
	Rows       []HistoryRowView
}
type RecentEntryView struct {
	Date        string
	Status      string
	StatusStyle string
	Note        string
}
type StudentSummaryView struct {
	StudentName string
	TotalDays   int
	Present     int
	Absent      int
	Late        int
	Excused     int
	Percent     string
	PercentNum  string
	BarColor    string
	IsLow       bool
	Recents     []RecentEntryView
}
