package lib

import (
	"testing"

	usersLib "github.com/lariv-in/lariv/plugins/users/lib"
)

func TestComputeCBSEGrade(t *testing.T) {
	cases := []struct {
		pct   float64
		grade string
	}{
		{95, "A1"},
		{91, "A1"},
		{85, "A2"},
		{75, "B1"},
		{65, "B2"},
		{55, "C1"},
		{45, "C2"},
		{33, "D"},
		{20, "E"},
	}
	for _, tc := range cases {
		g, remark := ComputeCBSEGrade(tc.pct)
		if g != tc.grade {
			t.Errorf("ComputeCBSEGrade(%v) = %q, want %q", tc.pct, g, tc.grade)
		}
		if remark == "" {
			t.Errorf("ComputeCBSEGrade(%v) returned empty remark", tc.pct)
		}
	}
}

func TestFormatCurrencyIndian(t *testing.T) {
	if got := FormatCurrencyIndian(0); got != "₹0" {
		t.Fatalf("got %q", got)
	}
	if got := FormatCurrencyIndian(18500); got != "₹18,500" {
		t.Fatalf("got %q", got)
	}
	if got := FormatCurrencyIndian(1234567); got != "₹12,34,567" {
		t.Fatalf("got %q", got)
	}
	if got := FormatCurrencyIndian(-4500); got != "-₹4,500" {
		t.Fatalf("got %q", got)
	}
}

func TestRolesHelpers(t *testing.T) {
	if !IsAdmin(RolePrincipal, false) || !IsAdmin(RoleSchoolAdmin, false) || !IsAdmin(usersLib.RoleAdmin, false) {
		t.Fatal("expected admin roles")
	}
	if !IsAdmin(RoleStudent, true) {
		t.Fatal("superuser should be admin")
	}
	if IsAdmin(RoleTeacher, false) {
		t.Fatal("teacher should not be admin")
	}
	if !IsStaff(RoleTeacher, false) || !IsStaff(RoleAccountant, false) || !IsStaff(RoleAdmissions, false) || !IsStaff(RoleLibrarian, false) {
		t.Fatal("expected staff roles")
	}
	if IsStaff(RoleStudent, false) || IsStaff(RoleParent, false) {
		t.Fatal("student/parent should not be staff")
	}
}

func TestParseSortSpec(t *testing.T) {
	col, dir := ParseSortSpec("-name")
	if col != "name" || dir != "desc" {
		t.Fatalf("got %q %q", col, dir)
	}
	col, dir = ParseSortSpec("roll_no:asc")
	if col != "roll_no" || dir != "asc" {
		t.Fatalf("got %q %q", col, dir)
	}
}
