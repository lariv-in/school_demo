package lib

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"hash/fnv"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode"

	"github.com/lariv-in/lariv/core"
	httplib "github.com/lariv-in/lariv/plugins/http_server/lib"
)

// RoutePath resolves a named route with positional path parameters and logs errors
// instead of silently masking broken links.
func RoutePath(app *core.App, owner, name string, values ...string) string {
	p, err := httplib.Path(app, owner, name, values...)
	if err != nil {
		log.Printf("school routePath error owner=%s name=%s values=%v: %v", owner, name, values, err)
		return ""
	}
	return p
}

// WhatsAppURL builds a https://wa.me/{digits}?text={encoded} share URL.
func WhatsAppURL(phone, text string) string {
	var digits strings.Builder
	for _, r := range phone {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		}
	}
	if digits.Len() == 0 {
		return ""
	}
	return "https://wa.me/" + digits.String() + "?text=" + percentEncodeWhatsApp(text)
}

func percentEncodeWhatsApp(s string) string {
	const hex = "0123456789ABCDEF"
	var out strings.Builder
	out.Grow(len(s))
	for i := 0; i < len(s); i++ {
		b := s[i]
		if (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') || b == '-' || b == '_' || b == '.' || b == '~' {
			out.WriteByte(b)
		} else if b == ' ' {
			out.WriteString("%20")
		} else {
			out.WriteByte('%')
			out.WriteByte(hex[b>>4])
			out.WriteByte(hex[b&0x0F])
		}
	}
	return out.String()
}

// Initials returns up to 2 uppercase initials for an avatar circle.
func Initials(name string) string {
	parts := strings.Fields(strings.TrimSpace(name))
	if len(parts) == 0 {
		return "?"
	}
	r1 := []rune(parts[0])
	if len(parts) == 1 {
		if len(r1) >= 2 {
			return strings.ToUpper(string(r1[:2]))
		}
		return strings.ToUpper(string(r1[:1]))
	}
	r2 := []rune(parts[len(parts)-1])
	return strings.ToUpper(string(r1[:1]) + string(r2[:1]))
}

// AvatarColor returns a deterministic muted brand color for avatar badges.
func AvatarColor(seed string) string {
	palette := []string{"#1e3a5f", "#0f766e", "#b45309", "#4338ca", "#7e22ce", "#0369a1", "#15803d", "#9f1239"}
	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.ToLower(strings.TrimSpace(seed))))
	return palette[int(h.Sum32())%len(palette)]
}

// StatusBadgeStyle returns theme-safe inline CSS for status pill badges.
func StatusBadgeStyle(status string) string {
	color := "#64748b"
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "active", "present", "published", "paid", "pass", "marked", "current":
		color = "#16a34a"
	case "transferred", "late", "draft", "partially paid", "pending", "average", "needs review":
		color = "#d97706"
	case "graduated", "excused", "sent", "core":
		color = "#2563eb"
	case "absent", "fail", "ab", "withdrawn", "overdue":
		color = "#dc2626"
	case "elective":
		color = "#7c3aed"
	case "archived", "not sent", "inactive":
		color = "#6b7280"
	}
	return fmt.Sprintf("display:inline-flex;align-items:center;gap:0.25rem;padding:0.15rem 0.55rem;font-size:0.75rem;font-weight:600;line-height:1.3;white-space:nowrap;color:%s;background:color-mix(in srgb,%s 14%%,transparent);", color, color)
}

// GradeBadgeStyle returns theme-safe inline CSS for CBSE grade pills.
func GradeBadgeStyle(grade string) string {
	color := "#64748b"
	switch strings.ToUpper(strings.TrimSpace(grade)) {
	case "A1", "A2":
		color = "#16a34a"
	case "B1", "B2":
		color = "#2563eb"
	case "C1", "C2":
		color = "#d97706"
	case "D", "E", "AB":
		color = "#dc2626"
	}
	return fmt.Sprintf("display:inline-flex;align-items:center;justify-content:center;min-width:2.1rem;padding:0.15rem 0.5rem;border-radius:0.375rem;font-size:0.75rem;font-weight:700;color:%s;background:color-mix(in srgb,%s 15%%,transparent);border:1px solid color-mix(in srgb,%s 32%%,transparent);", color, color, color)
}

// RowAccentStyle returns a subtle left border accent matching record status.
func RowAccentStyle(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "active", "published", "present", "paid", "marked":
		return "border-left: 3px solid #16a34a;"
	case "transferred", "draft", "late", "partially paid", "pending":
		return "border-left: 3px solid #d97706;"
	case "graduated", "excused":
		return "border-left: 3px solid #2563eb;"
	case "absent", "fail":
		return "border-left: 3px solid #dc2626;"
	default:
		return "border-left: 3px solid #9ca3af; opacity: 0.85;"
	}
}

// ProgressColor returns green/amber/red based on a 0–100 percentage.
func ProgressColor(pct float64) string {
	if pct >= 85 {
		return "#16a34a"
	}
	if pct >= 75 {
		return "#d97706"
	}
	return "#dc2626"
}

// SortHref builds a query URL toggling sort ascending/descending for col while keeping existing filters.
func SortHref(basePath string, current url.Values, col, currentSort string) (href string, dir string) {
	curCol, curDir := ParseSortSpec(currentSort)
	nextSort := col
	if strings.EqualFold(curCol, col) {
		dir = curDir
		if curDir == "asc" {
			nextSort = "-" + col
		}
	}
	q := url.Values{}
	for k, vs := range current {
		if k == "page" || k == "sort" {
			continue
		}
		q[k] = append([]string(nil), vs...)
	}
	q.Set("sort", nextSort)
	if enc := q.Encode(); enc != "" {
		return basePath + "?" + enc, dir
	}
	return basePath, dir
}

// PageHref builds a query URL for a specific page number preserving filters and sort.
func PageHref(basePath string, current url.Values, page int) string {
	q := url.Values{}
	for k, vs := range current {
		if k == "page" {
			continue
		}
		q[k] = append([]string(nil), vs...)
	}
	q.Set("page", strconv.Itoa(page))
	return basePath + "?" + q.Encode()
}

// SafeFilename sanitizes a base filename to ASCII alphanumerics, '-' and '_'.
func SafeFilename(base, ext string) string {
	var b strings.Builder
	for _, r := range base {
		if r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_') {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	name := strings.Trim(b.String(), "_")
	if name == "" {
		name = "export"
	}
	return name + "." + strings.TrimPrefix(ext, ".")
}

// CSVResponse writes an RFC 4180 CSV download response.
func CSVResponse(w http.ResponseWriter, baseName string, headers []string, rows [][]string) error {
	var buf bytes.Buffer
	cw := csv.NewWriter(&buf)
	if err := cw.Write(headers); err != nil {
		return err
	}
	for _, row := range rows {
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return err
	}
	filename := SafeFilename(baseName, "csv")
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	w.WriteHeader(http.StatusOK)
	_, err := w.Write(buf.Bytes())
	return err
}

// SubjectColor returns a deterministic accent color for timetable cards.
func SubjectColor(code string) string {
	palette := []string{"#1e3a5f", "#0f766e", "#b45309", "#4338ca", "#7c3aed", "#0369a1", "#15803d", "#be123c"}
	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.ToUpper(strings.TrimSpace(code))))
	return palette[int(h.Sum32())%len(palette)]
}

// IsHTMXOrPartial returns whether the request came from Lariv's fragment loader.
func IsHTMXOrPartial(r *http.Request) bool {
	return httplib.IsPartial(r) || httplib.IsNav(r)
}

// FormatMarksString formats marks cleanly (92 instead of 92.0, 87.5 stays 87.5).
func FormatMarksString(v float64) string {
	s := fmt.Sprintf("%.1f", v)
	return strings.TrimSuffix(s, ".0")
}
