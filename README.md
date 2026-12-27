# kit: Small helper functions

Money, Khmer numbers and dates, phone numbers, links and IDs. Only functions: no `Config`, no `Init`, no database, no other libraries.

## Configuration

```go
import "github.com/SORNISITH/kit"

price := kit.Money(1250, "USD")               // "$12.50"
riel := kit.Money(40000, "KHR")               // "40,000៛"
cents, err := kit.Cents("$1,250.50", "USD")   // 125050
phone, err := kit.Phone("012 345 678", "855") // "+85512345678"
day := kit.KhmerDate(time.Now())              // "ថ្ងៃទី២៧ ខែធ្នូ ឆ្នាំ២០២៦"
```

### Config

| Setting | Type | Default |
| --- | --- | --- |
| none | - | - |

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
| `Phone(text, country string) (string, error)` | `"012 345 678", "855"` | `+85512345678` |
| `Slug(text string) string` | `"Green tea, 100 g!"` | `green-tea-100-g` |
| `Short(text string, most int) string` | `"Hello world", 6` | `Hello…` |
| `ID() string` | - | 26 letters and numbers, nobody can guess it |

## Endpoints

| Method | Path | Returns |
| --- | --- | --- |
| none | - | - |

## Limits

- Money is a whole number of cents, and of riel for `KHR`. Never use `float64` for money.
- `Cents` takes `1,250.50`, not `1.250,50`.
- `Phone` checks the length, not if the number exists.
