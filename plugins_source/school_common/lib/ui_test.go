package lib

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestWhatsAppURL(t *testing.T) {
	u := WhatsAppURL("+91 98103-00001", "Hello Parent!")
	if !strings.HasPrefix(u, "https://wa.me/919810300001?text=Hello%20Parent%21") {
		t.Fatalf("unexpected WhatsAppURL: %q", u)
	}
	if WhatsAppURL("", "hi") != "" {
		t.Fatal("expected empty URL for empty phone")
	}
}

func TestInitialsAndColors(t *testing.T) {
	if got := Initials("Aarav Mehta"); got != "AM" {
		t.Fatalf("got %q", got)
	}
	if got := Initials("Kavita"); got != "KA" {
		t.Fatalf("got %q", got)
	}
	if got := Initials(""); got != "?" {
		t.Fatalf("got %q", got)
	}
	if AvatarColor("ENG") != AvatarColor("eng") {
		t.Fatal("expected deterministic color")
	}
}

func TestSortHrefAndPageHref(t *testing.T) {
	q := url.Values{"status": {"active"}, "page": {"3"}}
	href, dir := SortHref("/dashboard/school/students/list", q, "name", "name")
	if dir != "asc" || !strings.Contains(href, "sort=-name") || !strings.Contains(href, "status=active") || strings.Contains(href, "page=") {
		t.Fatalf("unexpected SortHref: href=%q dir=%q", href, dir)
	}
	ph := PageHref("/dashboard/school/students/list", q, 2)
	if !strings.Contains(ph, "page=2") || !strings.Contains(ph, "status=active") {
		t.Fatalf("unexpected PageHref: %q", ph)
	}
}

func TestCSVResponse(t *testing.T) {
	rr := httptest.NewRecorder()
	if err := CSVResponse(rr, "Students Export!", []string{"ID", "Name"}, [][]string{{"1", "Aarav Mehta"}}); err != nil {
		t.Fatal(err)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Fatalf("unexpected content-type: %q", ct)
	}
	if !strings.Contains(rr.Body.String(), "ID,Name\n1,Aarav Mehta") {
		t.Fatalf("unexpected csv body: %q", rr.Body.String())
	}
}

func TestStatusBadgeStyleFlat(t *testing.T) {
	for _, st := range []string{"active", "draft", "absent", "inactive", "paid", "sent"} {
		css := StatusBadgeStyle(st)
		if strings.Contains(css, "border-radius") {
			t.Errorf("StatusBadgeStyle(%q) should not contain border-radius: %q", st, css)
		}
		if strings.Contains(css, "border:") {
			t.Errorf("StatusBadgeStyle(%q) should not contain border: %q", st, css)
		}
	}
}
