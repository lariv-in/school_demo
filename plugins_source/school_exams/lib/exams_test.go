package lib

import "testing"

func TestFormatMarksAndType(t *testing.T) {
	if got := formatMarks(92.0); got != "92" {
		t.Fatalf("got %q", got)
	}
	if got := formatMarks(87.5); got != "87.5" {
		t.Fatalf("got %q", got)
	}
	if got := examTypeLabel("unit_test"); got != "Unit Test" {
		t.Fatalf("got %q", got)
	}
}
