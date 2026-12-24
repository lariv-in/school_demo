package lib

import "testing"

func TestStudentSummaryPercent(t *testing.T) {
	s := StudentSummaryData{TotalDays: 20, Present: 15, Late: 2, Absent: 2, Excused: 1}
	if got := s.Percent(); got != 85 {
		t.Fatalf("got %v, want 85", got)
	}
	if got := (StudentSummaryData{}).Percent(); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}
