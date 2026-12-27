// Package kit:
//
//	price := kit.Money(1250, "USD")                 // "$12.50"
//	cents, err := kit.Cents("12.50", "USD")         // 1250
//	phone, err := kit.Phone("012 345 678", "855")   // "+85512345678"
//	day := kit.KhmerDate(time.Now())                // "ថ្ងៃទី២៧ ខែធ្នូ ឆ្នាំ២០២៦"
package kit

import (
	"crypto/rand"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var (
	months   = [...]string{"មករា", "កុម្ភៈ", "មីនា", "មេសា", "ឧសភា", "មិថុនា", "កក្កដា", "សីហា", "កញ្ញា", "តុលា", "វិច្ឆិកា", "ធ្នូ"}
	days     = [...]string{"អាទិត្យ", "ចន្ទ", "អង្គារ", "ពុធ", "ព្រហស្បតិ៍", "សុក្រ", "សៅរ៍"}
	notDigit = regexp.MustCompile(`[^0-9]`)
	amount   = regexp.MustCompile(`^(\d{1,3}(?:,\d{3})+|\d+)(?:\.(\d{1,2}))?$`)
)

// Money [Public]: 1250, "USD" -> "$12.50"; 40000, "KHR" -> "40,000៛"; 1250, "EUR" -> "12.50 EUR".
func Money(cents int64, currency string) string {
	sign, part, n := "", "", uint64(cents)
	if cents < 0 {
		sign, n = "-", -n
	}
	if currency != "KHR" {
		part, n = fmt.Sprintf(".%02d", n%100), n/100
	}
	whole := strconv.FormatUint(n, 10)
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	switch currency {
	case "USD":
		return sign + "$" + whole + part
	case "KHR":
		return sign + whole + "៛"
	}
	return sign + whole + part + " " + currency
}

// Cents [Public]: reads what a person wrote, "$1,250.50", "USD" -> 125050; "៤០,០០០៛", "KHR" -> 40000.
func Cents(text, currency string) (int64, error) {
	text = strings.TrimSpace(strings.Trim(strings.TrimSpace(Digits(text)), "$៛"))
	found := amount.FindStringSubmatch(text)
	if found == nil || currency == "KHR" && found[2] != "" {
		return 0, errors.New("write the price like 12.50")
	}
	number := strings.ReplaceAll(found[1], ",", "")
	if currency != "KHR" {
		number += (found[2] + "00")[:2]
	}
	cents, err := strconv.ParseInt(number, 10, 64)
	if err != nil {
		return 0, errors.New("the price is too big")
	}
	return cents, nil
}

// Percent [Public]: 2.5% of $12.50: 1250, 250 -> 31; rounded to the nearest cent.
func Percent(cents, points int64) int64 {
	whole, rest, half := cents/10_000*points, cents%10_000*points, int64(5_000)
	if rest < 0 {
		half = -half
	}
	return whole + (rest+half)/10_000
}

// KhmerDigits [Public]: "2026" -> "២០២៦".
func KhmerDigits(text string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r - '0' + '០'
		}
		return r
	}, text)
}

// Digits [Public]: "២០២៦" -> "2026", for numbers that people write in a form.
func Digits(text string) string {
	return strings.Map(func(r rune) rune {
		if r >= '០' && r <= '៩' {
			return r - '០' + '0'
		}
		return r
	}, text)
}

// KhmerDate [Public]: "ថ្ងៃទី២៧ ខែធ្នូ ឆ្នាំ២០២៦", the day in the time zone of t.
func KhmerDate(t time.Time) string {
	return KhmerDigits(fmt.Sprintf("ថ្ងៃទី%d ខែ%s ឆ្នាំ%d", t.Day(), months[t.Month()-1], t.Year()))
}

// KhmerDay [Public]: "ថ្ងៃអាទិត្យ ទី២៧ ខែធ្នូ ឆ្នាំ២០២៦", with the name of the day.
func KhmerDay(t time.Time) string {
	return KhmerDigits(fmt.Sprintf("ថ្ងៃ%s ទី%d ខែ%s ឆ្នាំ%d", days[t.Weekday()], t.Day(), months[t.Month()-1], t.Year()))
}

// Today [Public]: 00:00 of today in a zone; Today(zone).AddDate(0, 0, -6) = the last 7 days.
func Today(zone *time.Location) time.Time {
	now := time.Now().In(zone)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, zone)
}

// Phone [Public]: "012 345 678", "855" -> "+85512345678".
func Phone(text, country string) (string, error) {
	text = strings.TrimSpace(Digits(text))
	digits := notDigit.ReplaceAllString(text, "")
	switch {
	case strings.HasPrefix(text, "+"):
	case strings.HasPrefix(digits, "00"):
		digits = digits[2:]
	case strings.HasPrefix(digits, "0"):
		digits = country + digits[1:]
	case strings.HasPrefix(digits, country) && len(digits) > 9:
	default:
		digits = country + digits
	}
	// +855 (0)12 345 678
	if strings.HasPrefix(digits, country+"0") {
		digits = country + digits[len(country)+1:]
	}
	if len(digits) < 9 || len(digits) > 15 || digits[0] == '0' {
		return "", errors.New("this phone number is not right")
	}
	return "+" + digits, nil
}

// Slug [Public]: "Green tea, 100 g!" -> "green-tea-100-g", for a link; letters of every language stay, 100 at most.
func Slug(text string) string {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsDigit(r)
	})
	return strings.Trim(cut(strings.Join(words, "-"), 100), "-")
}

// Short [Public]: "Hello world", 6 -> "Hello…", never more than most letters.
func Short(text string, most int) string {
	if len([]rune(text)) <= most {
		return text
	}
	return strings.TrimSpace(cut(text, most-1)) + "…"
}

// ID [Public]: a new ID that nobody can guess, for a row or a link.
func ID() string { return strings.ToLower(rand.Text()) }

// Code [Public]: "K7QF-29XM", easy to read and to say, for an order or a ticket.
func Code() string {
	const letters = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // 32, without I O 0 1
	random := make([]byte, 8)
	_, _ = rand.Read(random)
	for i := range random {
		random[i] = letters[random[i]%32]
	}
	return string(random[:4]) + "-" + string(random[4:])
}

// cut [Private]: the first letters of a text.
func cut(text string, most int) string {
	letters := []rune(text)
	return string(letters[:min(len(letters), max(most, 0))])
}
