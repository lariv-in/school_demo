package fragments

import (
	"context"

	"github.com/a-h/templ"
	webcomponents "github.com/lariv-in/lariv/plugins/web_components/lib"
)

type pageKey struct{}

type Page struct {
	Title   string
	Crumbs  []Crumb
	Sidebar templ.Component
	Main    templ.Component
	Modal   bool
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
type SortHeader struct {
	Label string
	Dir   string
	Href  string
}
type StatCard struct {
	Label  string
	Value  string
	Sub    string
	Accent string
}

type StudentRowView struct {
	ID            string
	StudentNo     string
	RollNo        string
	FullName      string
	Initials      string
	AvatarColor   string
	BatchName     string
	BloodGroup    string
	GuardianName  string
	GuardianPhone string
	WhatsAppURL   string
	Status        string
	StatusLabel   string
	StatusStyle   string
	RowStyle      string
	Href          string
}
type StrengthRowView struct {
	BatchName  string
	Count      string
	Capacity   string
	PercentNum string
	BarColor   string
	Href       string
}
type DashboardView struct {
	Title       string
	Subtitle    string
	Stats       []StatCard
	IsPortal    bool
	Students    []StudentRowView
	Strengths   []StrengthRowView
	CanManage   bool
	ViewAllHref string
	ExportHref  string
	CreateHref  string
}
type ListView struct {
	Action        string
	ExportHref    string
	Query         string
	Status        string
	Gender        string
	Sort          string
	Page          int
	Pages         int
	PageSize      int
	PrevHref      string
	NextHref      string
	Columns       []webcomponents.ColumnOption
	Enabled       map[string]bool
	Batches       []SelectOption
	Rows          []StudentRowView
	Total         string
	CanManage     bool
	CreateHref    string
	SortStudentNo SortHeader
	SortRoll      SortHeader
	SortName      SortHeader
	SortBatch     SortHeader
	SortStatus    SortHeader
}
type AcademicRecordRowView struct {
	SemesterName string
	BatchName    string
	RollNo       string
	Status       string
	StatusStyle  string
	BatchHref    string
}
type FeeInvoiceRowView struct {
	Number      string
	Date        string
	Amount      string
	Status      string
	StatusStyle string
	Remarks     string
	Href        string
}
type DetailView struct {
	ID               string
	StudentNo        string
	RollNo           string
	FullName         string
	Initials         string
	AvatarColor      string
	DOB              string
	Gender           string
	BloodGroup       string
	Status           string
	StatusLabel      string
	StatusStyle      string
	AdmissionDate    string
	BatchName        string
	BatchHref        string
	SemesterName     string
	GuardianName     string
	GuardianRelation string
	GuardianPhone    string
	GuardianEmail    string
	WhatsAppURL      string
	Address          string
	UserName         string
	ParentUserName   string
	Remarks          string
	CanManage        bool
	EditHref         string
	DeleteHref       string
	AcademicRecords  []AcademicRecordRowView
	FeeInvoices      []FeeInvoiceRowView
	TotalBilled      string
	Related          []templ.Component
}
type FormView struct {
	Method           string
	Action           string
	Title            string
	Cancel           string
	DeleteHref       string
	Error            string
	StudentNo        string
	RollNo           string
	FirstName        string
	LastName         string
	DOB              string
	Gender           string
	BloodGroup       string
	Status           string
	AdmissionDate    string
	GuardianName     string
	GuardianRelation string
	GuardianPhone    string
	GuardianEmail    string
	Address          string
	City             string
	State            string
	PinCode          string
	Remarks          string
	Batches          []SelectOption
	Users            []SelectOption
	ParentUsers      []SelectOption
	FeeParties       []SelectOption
}
type DeleteConfirmView struct {
	Title   string
	Message string
	Action  string
	Cancel  string
}

func colEnabled(m map[string]bool, key string) bool {
	if len(m) == 0 {
		return true
	}
	return m[key]
}
