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

type ProgramRowView struct {
	ID          string
	Name        string
	Code        string
	Description string
	EditHref    string
	DeleteHref  string
}
type ProgramsListView struct {
	Rows       []ProgramRowView
	CanManage  bool
	CreateHref string
	Error      string
	Notice     string
}
type ProgramFormView struct {
	Method      string
	Title       string
	Action      string
	Cancel      string
	DeleteHref  string
	Error       string
	Name        string
	Code        string
	Description string
}

type SemesterRowView struct {
	ID             string
	Name           string
	Code           string
	StartDate      string
	EndDate        string
	IsActive       bool
	IsCurrent      bool
	SetCurrentHref string
	EditHref       string
	DeleteHref     string
}
type SemestersListView struct {
	Rows       []SemesterRowView
	CanManage  bool
	CreateHref string
	Error      string
	Notice     string
}
type SemesterFormView struct {
	Method     string
	Title      string
	Action     string
	Cancel     string
	DeleteHref string
	Error      string
	Name       string
	Code       string
	StartDate  string
	EndDate    string
	IsActive   bool
	IsCurrent  bool
}

type TeacherRowView struct {
	ID             string
	Code           string
	Name           string
	Email          string
	Qualifications string
	Initials       string
	AvatarColor    string
	Href           string
	EditHref       string
	DeleteHref     string
}
type TeachersListView struct {
	Action     string
	Query      string
	Sort       string
	Rows       []TeacherRowView
	Total      string
	CanManage  bool
	CreateHref string
	SortCode   SortHeader
	SortName   SortHeader
	SortEmail  SortHeader
}
type TeacherFormView struct {
	Method         string
	Title          string
	Action         string
	Cancel         string
	DeleteHref     string
	Error          string
	Code           string
	Qualifications string
	UserOptions    []SelectOption
}
type TeacherDetailView struct {
	ID             string
	Code           string
	Name           string
	Email          string
	Qualifications string
	Initials       string
	AvatarColor    string
	CanManage      bool
	EditHref       string
	DeleteHref     string
	Batches        []BatchRowView
	Courses        []CourseRowView
}

type BatchRowView struct {
	ID           string
	SemesterName string
	ProgramName  string
	DisplayName  string
	Code         string
	Level        string
	RoomNumber   string
	Capacity     string
	Enrolled     string
	OccupancyPct string
	OccupancyNum string
	BarColor     string
	ClassTeacher string
	Initials     string
	AvatarColor  string
	Href         string
}
type DashboardView struct {
	Stats         []StatCard
	Batches       []BatchRowView
	CanManage     bool
	NewBatchHref  string
	NewCourseHref string
	ProgramsHref  string
	SemestersHref string
	BatchesHref   string
	CoursesHref   string
	TeachersHref  string
}
type BatchesListView struct {
	Action          string
	Query           string
	Sort            string
	SemesterOptions []SelectOption
	Rows            []BatchRowView
	Total           string
	CanManage       bool
	CreateHref      string
	SortName        SortHeader
	SortRoom        SortHeader
	SortEnrolled    SortHeader
	SortTeacher     SortHeader
}
type BatchFormView struct {
	Method      string
	Action      string
	Title       string
	Cancel      string
	DeleteHref  string
	Error       string
	Name        string
	Code        string
	Level       string
	Description string
	GradeLevel  string
	RoomNumber  string
	Capacity    string
	PeriodsPerDay string
	IsActive    bool
	Semesters   []SelectOption
	Programs    []SelectOption
	Teachers    []SelectOption
}

type BatchCourseRowView struct {
	ID             string
	CourseCode     string
	CourseName     string
	Color          string
	TeacherName    string
	PeriodsPerWeek string
	DeleteHref     string
}
type BatchTeacherRowView struct {
	TeacherID      string
	TeacherCode    string
	TeacherName    string
	Qualifications string
	Href           string
	DeleteHref     string
}
type TimetableCell struct {
	Filled      bool
	CourseCode  string
	CourseName  string
	Teacher     string
	TimeRange   string
	Room        string
	Color       string
	EditHref    string
}
type TimetableDayRow struct {
	DayName string
	Cells   []TimetableCell
}
type TimetableFormView struct {
	Action         string
	Cancel         string
	ClearHref      string
	Title          string
	DayOfWeek      string
	PeriodNo       string
	StartTime      string
	EndTime        string
	RoomNumber     string
	CourseOptions  []SelectOption
	TeacherOptions []SelectOption
}
type EnrolledStudentView struct {
	RollNo      string
	StudentNo   string
	FullName    string
	Initials    string
	AvatarColor string
	Status      string
	StatusStyle string
	AttLabel    string
	AttColor    string
	Href        string
}
type BatchDetailView struct {
	ID              string
	DisplayName     string
	SemesterName    string
	ProgramName     string
	Level           string
	Description     string
	RoomNumber      string
	Capacity        string
	EnrolledCount   string
	OccupancyLabel  string
	OccupancyColor  string
	ClassTeacher    string
	CanManage       bool
	EditHref        string
	DeleteHref      string
	AttendanceHref  string
	StudentsHref    string
	AddCourseHref   string
	AddTeacherHref  string
	Courses         []BatchCourseRowView
	Teachers        []BatchTeacherRowView
	CourseOptions   []SelectOption
	TeacherOptions  []SelectOption
	PeriodsPerDay   string
	HiddenSlotsNote string
	PeriodHeaders   []string
	Matrix          []TimetableDayRow
	Roster          []EnrolledStudentView
}

type CourseRowView struct {
	ID         string
	Code       string
	Name       string
	Level      string
	Subject    string
	Color      string
	Department string
	Type       string
	TypeStyle  string
	MaxMarks   string
	IsActive   bool
	EditHref   string
	DeleteHref string
}
type CoursesListView struct {
	Action      string
	Query       string
	Kind        string
	Sort        string
	DeptOptions []SelectOption
	Rows        []CourseRowView
	Total       string
	CanManage   bool
	CreateHref  string
	SortCode    SortHeader
	SortName    SortHeader
	SortDept    SortHeader
}
type CourseFormView struct {
	Method      string
	Title       string
	Action      string
	Cancel      string
	DeleteHref  string
	Error       string
	Code        string
	Name        string
	Level       string
	Subject     string
	Department  string
	Description string
	MaxMarks    string
	IsElective  bool
	IsActive    bool
}
type DeleteConfirmView struct {
	Title   string
	Message string
	Action  string
	Cancel  string
}
