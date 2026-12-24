package lib

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// SchoolName is the display name for the demo school.
const SchoolName = "Aravalli Public School"

// FormatCurrencyIndian formats an integer rupee amount using Indian digit grouping (e.g. ₹12,34,567).
func FormatCurrencyIndian(amount int64) string {
	if amount == 0 {
		return "₹0"
	}
	neg := amount < 0
	var digits string
	if neg {
		digits = strconv.FormatUint(uint64(-amount), 10)
	} else {
		digits = strconv.FormatInt(amount, 10)
	}
	var formatted string
	if len(digits) <= 3 {
		formatted = digits
	} else {
		tail := digits[len(digits)-3:]
		head := digits[:len(digits)-3]
		var groups []string
		for len(head) > 2 {
			groups = append(groups, head[len(head)-2:])
			head = head[:len(head)-2]
		}
		if len(head) > 0 {
			groups = append(groups, head)
		}
		for i, j := 0, len(groups)-1; i < j; i, j = i+1, j-1 {
			groups[i], groups[j] = groups[j], groups[i]
		}
		formatted = strings.Join(groups, ",") + "," + tail
	}
	if neg {
		return "-₹" + formatted
	}
	return "₹" + formatted
}

// FormatDateIN formats a date using Indian display conventions (e.g. 22 Dec 2026).
func FormatDateIN(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("02 Jan 2006")
}

// FormatDateISO formats a date as YYYY-MM-DD for HTML date inputs.
func FormatDateISO(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02")
}

// FormatPercent formats a percentage to one decimal place (e.g. 87.5%).
func FormatPercent(pct float64) string {
	return fmt.Sprintf("%.1f%%", pct)
}

// ComputeCBSEGrade converts a percentage (0–100) into the CBSE 8-point grade and remark.
func ComputeCBSEGrade(pct float64) (grade string, remark string) {
	switch {
	case pct >= 91:
		return "A1", "Outstanding"
	case pct >= 81:
		return "A2", "Excellent"
	case pct >= 71:
		return "B1", "Very Good"
	case pct >= 61:
		return "B2", "Good"
	case pct >= 51:
		return "C1", "Above Average"
	case pct >= 41:
		return "C2", "Average"
	case pct >= 33:
		return "D", "Satisfactory"
	default:
		return "E", "Needs Improvement"
	}
}

// DayOfWeekName returns the display name for 1=Monday .. 7=Sunday.
func DayOfWeekName(day int) string {
	switch day {
	case 1:
		return "Monday"
	case 2:
		return "Tuesday"
	case 3:
		return "Wednesday"
	case 4:
		return "Thursday"
	case 5:
		return "Friday"
	case 6:
		return "Saturday"
	case 7:
		return "Sunday"
	default:
		return ""
	}
}
