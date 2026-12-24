package lib

import "time"

const (
	StatusActive      = "active"
	StatusTransferred = "transferred"
	StatusGraduated   = "graduated"
	StatusArchived    = "archived"
)

func StatusLabel(s string) string {
	switch s {
	case StatusTransferred:
		return "Transferred"
	case StatusGraduated:
		return "Graduated"
	case StatusArchived:
		return "Archived"
	default:
		return "Active"
	}
}

func ParseStatus(s string) string {
	switch s {
	case StatusTransferred, StatusGraduated, StatusArchived:
		return s
	default:
		return StatusActive
	}
}

type Student struct {
	ID                  int64
	StudentNo           string
	RollNo              string
	FirstName           string
	LastName            string
	FullName            string
	DOB                 *time.Time
	Gender              string
	BloodGroup          string
	Status              string
	AdmissionDate       *time.Time
	GuardianName        string
	GuardianRelation    string
	GuardianPhone       string
	GuardianEmail       string
	Address             string
	City                string
	State               string
	PinCode             string
	UserID              int64
	ParentUserID        int64
	TransactingPartyID  int64
	Remarks             string
	CurrentBatchID      int64
	CurrentBatchName    string
	CurrentSemesterName string
}

type AcademicRecord struct {
	ID           int64
	StudentID    int64
	SemesterID   int64
	SemesterName string
	BatchID      int64
	BatchName    string
	RollNo       string
	EnrolledOn   *time.Time
	Status       string
}

type StudentWrite struct {
	StudentNo          string
	RollNo             string
	FirstName          string
	LastName           string
	DOB                string
	Gender             string
	BloodGroup         string
	Status             string
	AdmissionDate      string
	GuardianName       string
	GuardianRelation   string
	GuardianPhone      string
	GuardianEmail      string
	Address            string
	City               string
	State              string
	PinCode            string
	BatchID            int64
	UserID             *int64
	ParentUserID       *int64
	TransactingPartyID *int64
	Remarks            string
}
