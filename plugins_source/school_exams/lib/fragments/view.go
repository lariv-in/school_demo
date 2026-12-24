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
type StatCard struct {
	Label  string
	Value  string
	Sub    string
	Accent string
}

type ExamRowView struct {
	ID           string
	Title        string
	SemesterName string
	TypeLabel    string
	MaxMarks     string
	PassingMarks string
	Status       string
	StatusStyle  string
	RowStyle     string
	Dates        string
	Href         string
}
type DashboardView struct {
	Action     string
	Type       string
	Status     string
	Stats      []StatCard
	Rows       []ExamRowView
	CanManage  bool
	CreateHref string
}
type ExamFormView struct {
	Method          string
	Title           string
	Action          string
	Cancel          string
	DeleteHref      string
	Error           string
	ExamTitle       string
	DurationMinutes string
	ExamAt          string
	ExamType        string
	StartDate       string
	EndDate         string
	Semesters       []SelectOption
	MaxMarks        string
	PassingMarks    string
	Remarks         string
}
type BatchLinkView struct {
	Name        string
	Completion  string
	PercentNum  string
	PercentText string
	BarColor    string
	MarksHref   string
	ResultsHref string
	CSVHref     string
}
type ExamDetailView struct {
	Title        string
	SemesterName string
	TypeLabel    string
	Duration     string
	MaxMarks     string
	PassingMarks string
	Dates        string
	Status       string
	StatusStyle  string
	PublishLabel string
	PubVariant   string
	PublishHref  string
	EditHref     string
	DeleteHref   string
	Remarks      string
	CanManage    bool
	Batches      []BatchLinkView
}
type CourseTabView struct {
	Code   string
	Name   string
	Active bool
	Href   string
}
type MarkEntryRowView struct {
	StudentID   string
	RollNo      string
	FullName    string
	Initials    string
	AvatarColor string
	StudentNo   string
	Marks       string
	Grade       string
	GradeStyle  string
	IsAbsent    bool
	Remarks     string
}
type MarksEntryView struct {
	SelectAction string
	SaveAction   string
	ResultsHref  string
	ExamTitle    string
	MaxMarks     string
	PassingMarks string
	BatchID      string
	CourseID     string
	Saved        bool
	Error        string
	Batches      []SelectOption
	Courses      []SelectOption
	Tabs         []CourseTabView
	Rows         []MarkEntryRowView
}
type ResultMatrixRowView struct {
	RollNo      string
	FullName    string
	IsTopper    bool
	Cells       []string
	Total       string
	Percent     string
	Grade       string
	GradeStyle  string
	Status      string
	StatusStyle string
	ReportHref  string
}
type ResultsView struct {
	ExamTitle    string
	SelectAction string
	ExportHref   string
	Batches      []SelectOption
	CourseCols   []string
	Rows         []ResultMatrixRowView
}
type StudentExamRowView struct {
	ExamTitle  string
	Courses    string
	Total      string
	Percent    string
	Grade      string
	GradeStyle string
	ReportHref string
}
type ReportLineView struct {
	Code       string
	Name       string
	Max        string
	Marks      string
	Grade      string
	GradeStyle string
	Status     string
	StatusSty  string
	Remarks    string
}
type ReportCardView struct {
	SchoolName   string
	LogoDataURI  string
	ExamTitle    string
	SemesterName string
	StudentName  string
	StudentNo    string
	RollNo       string
	BatchName    string
	Attendance   string
	RankText     string
	BatchAvg     string
	Total        string
	Percent      string
	OverallGrade string
	GradeStyle   string
	OverallNote  string
	Lines        []ReportLineView
}
type DeleteConfirmView struct {
	Title   string
	Message string
	Action  string
	Cancel  string
}
