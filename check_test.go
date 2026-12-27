package kit

import (
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestForm(t *testing.T) {
	if got, err := Text(" a\x00b\xff\r\nc ", 4); err != nil || got != "ab\nc" {
		t.Errorf("%q %v", got, err)
	}
	if _, err := Text("តែបៃ", 3); err == nil || err.Error() != "3 characters at most" {
		t.Error(err)
	}
	if got, err := Email(" user@example.com "); err != nil || got != "user@example.com" {
		t.Error(got, err)
	}
	for _, text := range []string{"", "user", "User <user@example.com>", "a@example.com, b@example.com", "a@example.com\nBcc: b@example.com", strings.Repeat("a", 250) + "@example.com"} {
		if _, err := Email(text); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
	if got, err := Link(" https://example.com/a "); err != nil || got != "https://example.com/a" {
		t.Error(got, err)
	}
	for _, text := range []string{"", "http://example.com", "javascript:alert(1)", "https://", "//example.com", "example.com"} {
		if _, err := Link(text); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
	for text, want := range map[string]string{"": "", "Sok": "Sok", "=1+1": "'=1+1", "+855": "'+855", "-5": "'-5", "@a": "'@a", "\t=1": "'\t=1", "ក": "ក"} {
		if got := Cell(text); got != want {
			t.Errorf("%q %q", got, want)
		}
	}
	if a, b := Code(), Code(); a == b || !regexp.MustCompile(`^[A-HJ-NP-Z2-9]{4}-[A-HJ-NP-Z2-9]{4}$`).MatchString(a) {
		t.Error(a, b)
	}
}

func TestPercent(t *testing.T) {
	for _, c := range [][3]int64{{1250, 250, 31}, {1000, 1000, 100}, {1, 5000, 1}, {-1, 5000, -1}, {0, 300, 0}, {1e17, 10000, 1e17}, {333, 3333, 111}} {
		if got := Percent(c[0], c[1]); got != c[2] {
			t.Error(c, got)
		}
	}
}

func TestDays(t *testing.T) {
	if got := KhmerDay(time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)); got != "ថ្ងៃអាទិត្យ ទី២៧ ខែធ្នូ ឆ្នាំ២០២៦" {
		t.Error(got)
	}
	zone := time.FixedZone("ICT", 7*3600)
	if got, ago := Today(zone), time.Since(Today(zone)); got.Hour() != 0 || got.Location() != zone || ago < 0 || ago > 24*time.Hour {
		t.Error(got, ago)
	}
}

func TestCalendar(t *testing.T) {
	e := Event{ID: "1\r\nX:1", Title: "Tea, cake; fun\nnow", Place: "Phnom Penh", URL: "https://example.com", Start: time.Date(2027, 1, 9, 17, 30, 0, 0, time.UTC)}
	got := string(Calendar(e))
	for _, want := range []string{"BEGIN:VCALENDAR\r\n", "\r\nUID:1X:1\r\n", "\r\nDTSTART:20270109T173000\r\n", "\r\nSUMMARY:Tea\\, cake\\; fun\\nnow\r\n", "\r\nEND:VCALENDAR\r\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is not in %q", want, got)
		}
	}
	e.AllDay = true
	if got := string(Calendar(e)); !strings.Contains(got, "\r\nDTSTART;VALUE=DATE:20270109\r\n") {
		t.Error(got)
	}
}

func TestLocal(t *testing.T) {
	for _, c := range []struct {
		from, host, header string
		want               bool
	}{
		{"127.0.0.1:5000", "localhost:7274", "", true}, {"[::1]:5000", "[::1]:7274", "", true}, {"[::1]:5000", "[::1]", "", true},
		{"192.168.1.5:5000", "localhost", "", false}, {"127.0.0.1:5000", "example.com", "", false}, {"127.0.0.1:5000", "localhost.example.com", "", false},
		{"127.0.0.1:5000", "localhost", "X-Forwarded-For", false}, {"127.0.0.1:5000", "localhost", "CF-Connecting-IP", false},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr, r.Host = c.from, c.host
		if c.header != "" {
			r.Header.Set(c.header, "203.0.113.9")
		}
		if got := Local(r); got != c.want {
			t.Error(c, got)
		}
	}
}
