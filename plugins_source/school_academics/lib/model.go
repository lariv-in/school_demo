package lib

import "time"

const (
	DefaultPeriodsPerDay = 5
	MinPeriodsPerDay     = 1
	MaxPeriodsPerDay     = 12
)

type Program struct {
	ID          int64
	Name        string
	Code        string
	Description string
}

type Semester struct {
	ID        int64
	Name      string
	Code      string
	StartAt   time.Time
	EndAt     time.Time
	IsActive  bool
	IsCurrent bool
}

type Teacher struct {
	ID             int64
	UserID         int64
	UserName       string
	UserEmail      string
	ProfilePhotoID int64
	Code           string
	Qualifications string
}

type Batch struct {
	ID               int64
	SemesterID       int64
	SemesterName     string
	ProgramID        int64
	ProgramName      string
	Name             string
	Code             string
	Level            string
	IsActive         bool
	Description      string
	GradeLevel       int
	RoomNumber       string
	Capacity         int
	PeriodsPerDay    int
	ClassTeacherID   int64
	ClassTeacherName string
}

func (b Batch) DisplayName() string {
	if b.Code != "" && b.Name != "" {
		return b.Name + " (" + b.Code + ")"
	}
	if b.Name != "" {
		return b.Name
	}
	return b.Code
}

type Course struct {
	ID          int64
	Name        string
	Code        string
	Level       string
	Subject     string
	IsActive    bool
	Description string
	Department  string
	IsElective  bool
	MaxMarks    float64
}

type BatchCourse struct {
	ID             int64
	BatchID        int64
	CourseID       int64
	CourseCode     string
	CourseName     string
	MaxMarks       float64
	TeacherID      int64
	TeacherName    string
	PeriodsPerWeek int
}

type BatchTeacher struct {
	BatchID        int64
	TeacherID      int64
	TeacherCode    string
	TeacherName    string
	Qualifications string
}

type CourseTeacher struct {
	CourseID    int64
	TeacherID   int64
	TeacherCode string
	TeacherName string
}

type TimetableSlot struct {
	ID          int64
	BatchID     int64
	CourseID    int64
	CourseCode  string
	CourseName  string
	TeacherID   int64
	TeacherName string
	DayOfWeek   int
	PeriodNo    int
	StartTime   string
	EndTime     string
	RoomNumber  string
}

type UserOption struct {
	ID   int64
	Name string
}

type TeacherOption struct {
	ID   int64
	Code string
	Name string
}
