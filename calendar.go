package kit

import (
	"strings"
	"time"
)

// Event [Public]: one entry of a calendar.
type Event struct {
	ID     string    // "order-12@example.com", the same ID changes the entry
	Title  string    // "Haircut"
	Place  string    // "Sok Salon, Phnom Penh"
	URL    string    // "https://example.com/booking/12"
	Start  time.Time // the clock at the place, the zone is not sent
	AllDay bool      // true: only the day
}

// Calendar [Public]: the file event.ics for "add to calendar", send it as "text/calendar; charset=utf-8".
func Calendar(e Event) []byte {
	safe := strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\n", `\n`, "\r", "")
	line := strings.NewReplacer("\n", "", "\r", "")
	start := "DTSTART:" + e.Start.Format("20060102T150405")
	if e.AllDay {
		start = "DTSTART;VALUE=DATE:" + e.Start.Format("20060102")
	}
	return []byte(strings.Join([]string{"BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//kit//EN", "BEGIN:VEVENT", "UID:" + line.Replace(e.ID), "DTSTAMP:" + time.Now().UTC().Format("20060102T150405Z"), start,
		"SUMMARY:" + safe.Replace(e.Title), "LOCATION:" + safe.Replace(e.Place), "URL:" + line.Replace(e.URL), "END:VEVENT", "END:VCALENDAR", ""}, "\r\n"))
}
