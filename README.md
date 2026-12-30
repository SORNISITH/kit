# kit: Small helper functions

**[Example](https://sornisith.github.io/example/kit)**

Money, Khmer numbers and dates, phone numbers, form checks, codes and calendar files. Only functions: no `Config`, no `Init`, no database, no other libraries.

## Configuration

```go
import "github.com/SORNISITH/kit"

price := kit.Money(1250, "USD")               // "$12.50"
riel := kit.Money(40000, "KHR")               // "40,000៛"
cents, err := kit.Cents("$1,250.50", "USD")   // 125050
phone, err := kit.Phone("012 345 678", "855") // "+85512345678"
day := kit.KhmerDate(time.Now())              // "ថ្ងៃទី២៧ ខែធ្នូ ឆ្នាំ២០២៦"
name, err := kit.Text(form.Name, 100)         // clean, 100 letters at most
email, err := kit.Email("user@example.com")   // "user@example.com"
file := kit.Calendar(kit.Event{ID: "12@example.com", Title: "Haircut", Start: start}) // event.ics
```

## Custom

```go
page := template.New("page.html").Funcs(template.FuncMap{"money": kit.Money, "khmer": kit.KhmerDigits})
// in the page: {{money .Cents "USD"}}
```

## API

| Function | Example | Result |
| --- | --- | --- |
| `Money(cents int64, currency string) string` | `1250, "EUR"` | `12.50 EUR` |
| `Cents(text, currency string) (int64, error)` | `"១២.៥០", "USD"` | `1250` |
| `KhmerDigits(text string) string` | `"2026"` | `២០២៦` |
| `Digits(text string) string` | `"២០២៦"` | `2026` |
| `KhmerDate(t time.Time) string` | `time.Now()` | `ថ្ងៃទី២៧ ខែធ្នូ ឆ្នាំ២០២៦` |
| `KhmerDay(t time.Time) string` | `time.Now()` | `ថ្ងៃអាទិត្យ ទី២៧ ខែធ្នូ ឆ្នាំ២០២៦` |
| `Today(zone *time.Location) time.Time` | `time.Local` | 00:00 of today |
| `Percent(cents, points int64) int64` | `1250, 250` (2.5%) | `31` |
| `Phone(text, country string) (string, error)` | `"012 345 678", "855"` | `+85512345678` |
| `Slug(text string) string` | `"Green tea, 100 g!"` | `green-tea-100-g` |
| `Short(text string, most int) string` | `"Hello world", 6` | `Hello…` |
| `ID() string` | - | 26 letters and numbers, nobody can guess it |
| `Code() string` | - | `K7QF-29XM`, easy to read |
| `Text(text string, most int) (string, error)` | `" Sok \r\n", 100` | `Sok` |
| `Email(text string) (string, error)` | `" user@example.com "` | `user@example.com` |
| `Link(text string) (string, error)` | `"http://example.com"` | error, only `https://` |
| `Cell(text string) string` | `"=1+1"` | `'=1+1`, no formula in Excel |
| `Calendar(e Event) []byte` | `Event{ID, Title, Place, URL, Start, AllDay}` | the file `event.ics` |
| `Local(r *http.Request) bool` | `c.Request` | `true` at this computer, for developer pages |

## Limits

- Money is a whole number of cents, and of riel for `KHR`. Never use `float64` for money.
- `Cents` takes `1,250.50`, not `1.250,50`.
- `Phone` checks the length, not if the number exists.
- `Percent` counts in hundredths of a percent: `250` is 2.5%, `10000` is 100%.
- `Email` and `Link` check the form, not if the address exists.
- `Code` has 40 random bits: use `ID` for a secret link, and limit the guesses.
