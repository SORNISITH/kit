package kit

import (
	"math"
	"testing"
	"time"
)

func TestMoney(t *testing.T) {
	for _, c := range []struct {
		cents          int64
		currency, want string
	}{
		{1250, "USD", "$12.50"}, {5, "USD", "$0.05"}, {-123456789, "USD", "-$1,234,567.89"}, {40000, "KHR", "40,000៛"}, {0, "KHR", "0៛"}, {100000, "EUR", "1,000.00 EUR"},
		{math.MinInt64, "KHR", "-9,223,372,036,854,775,808៛"},
	} {
		if got := Money(c.cents, c.currency); got != c.want {
			t.Error(got, c.want)
		}
	}
}

func TestCents(t *testing.T) {
	for text, want := range map[string]int64{"12.50": 1250, "12.5": 1250, "12": 1200, " $1,250.50 ": 125050, "១២.៥០": 1250, "0.29": 29, "1,000,000": 100000000} {
		if got, err := Cents(text, "USD"); err != nil || got != want {
			t.Error(text, got, err)
		}
	}
	for text, want := range map[string]int64{"40000": 40000, "៤០,០០០៛": 40000, "40,000 ៛": 40000} {
		if got, err := Cents(text, "KHR"); err != nil || got != want {
			t.Error(text, got, err)
		}
	}
	for _, text := range []string{"", "abc", "-5", "12,50", "1.234", "1e5", "1 2", ".5", "99999999999999999999"} {
		if got, err := Cents(text, "USD"); err == nil {
			t.Error("accepted ", text, got)
		}
	}
	if _, err := Cents("10.50", "KHR"); err == nil {
		t.Error("riel has no cents")
	}
}

func TestKhmer(t *testing.T) {
	if got := KhmerDate(time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)); got != "ថ្ងៃទី២៧ ខែធ្នូ ឆ្នាំ២០២៦" {
		t.Error(got)
	}
	if got := Digits(KhmerDigits("tel 0123456789")); got != "tel 0123456789" {
		t.Error(got)
	}
}

func TestPhone(t *testing.T) {
	for text, want := range map[string]string{"012 345 678": "+85512345678", "+855 (0)12 345 678": "+85512345678", "0085512345678": "+85512345678", "85512345678": "+85512345678", "០១២ ៣៤៥ ៦៧៨": "+85512345678", "+66 81 234 5678": "+66812345678"} {
		if got, err := Phone(text, "855"); err != nil || got != want {
			t.Error(text, got, err)
		}
	}
	for _, text := range []string{"", "12", "hello", "+0123456789", "1234567890123456789"} {
		if got, err := Phone(text, "855"); err == nil {
			t.Error("accepted ", text, got)
		}
	}
}

func TestText(t *testing.T) {
	if got := Slug(" Green tea, 100 g! តែបៃតង "); got != "green-tea-100-g-តែបៃតង" {
		t.Error(got)
	}
	if Short("Hello world", 6) != "Hello…" || Short("Hello", 5) != "Hello" || Short("តែបៃតង", 3) != "តែ…" || Short("abc", 0) != "…" {
		t.Error(Short("Hello world", 6), Short("តែបៃតង", 3), Short("abc", 0))
	}
	if a, b := ID(), ID(); a == b || len(a) < 20 {
		t.Error(a, b)
	}
}
