// Demo of kit: go run ./example, then open http://127.0.0.1:8175
package main

import (
	_ "embed"
	"html/template"
	"log"
	"net/http"
	"time"

	"github.com/SORNISITH/kit"
	themeui "github.com/SORNISITH/theme-ui"
	"github.com/gin-gonic/gin"
)

//go:embed index.html
var pageText string

var page = template.Must(template.New("page").Parse(pageText))

// check [Private]: stops the demo on a setup error.
func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	r := gin.New()
	check(themeui.New(themeui.Config{Router: r, Pick: func(c *gin.Context) themeui.Theme {
		name, _ := c.Cookie("theme")
		theme, _ := themeui.Find(name)
		return theme
	}}).Init())
	r.GET("/", func(c *gin.Context) {
		if name, set := c.GetQuery("theme"); set {
			if theme, ok := themeui.Find(name); ok {
				c.SetCookie("theme", theme.Name, 0, "/", "", false, true)
			} else {
				c.SetCookie("theme", "", -1, "/", "", false, true)
			}
			c.Redirect(http.StatusSeeOther, "/")
			return
		}
		name, _ := c.Cookie("theme")
		theme, _ := themeui.Find(name)
		now := time.Now()
		c.Header("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(c.Writer, gin.H{
			"Themes":    themeui.Themes,
			"Theme":     theme,
			"KhmerDay":  kit.KhmerDay(now),
			"KhmerDate": kit.KhmerDate(now),
			"MoneyUSD":  kit.Money(1250, "USD"),
			"MoneyKHR":  kit.Money(40000, "KHR"),
			"ID":        kit.ID(),
			"Code":      kit.Code(),
		}); err != nil {
			log.Print(err)
		}
	})
	r.POST("/api/format", func(c *gin.Context) {
		var in struct {
			Price    string `json:"price"`
			Currency string `json:"currency"`
			Phone    string `json:"phone"`
			Text     string `json:"text"`
		}
		_ = c.ShouldBindJSON(&in)
		cents, centsErr := kit.Cents(in.Price, in.Currency)
		phone, phoneErr := kit.Phone(in.Phone, "855")
		out := gin.H{
			"slug":         kit.Slug(in.Text),
			"short":        kit.Short(in.Text, 12),
			"khmer_digits": kit.KhmerDigits(in.Price),
			"id":           kit.ID(),
			"code":         kit.Code(),
		}
		if centsErr != nil {
			out["price_error"] = centsErr.Error()
		} else {
			out["cents"] = cents
			out["money"] = kit.Money(cents, in.Currency)
			out["fee_2_5_pct"] = kit.Money(kit.Percent(cents, 250), in.Currency)
		}
		if phoneErr != nil {
			out["phone_error"] = phoneErr.Error()
		} else {
			out["phone"] = phone
		}
		c.JSON(http.StatusOK, out)
	})
	r.GET("/event.ics", func(c *gin.Context) {
		ics := kit.Calendar(kit.Event{
			ID:    "demo-1@example.com",
			Title: "Team Sync",
			Place: "Phnom Penh",
			URL:   "http://127.0.0.1:8175/",
			Start: time.Now().Add(24 * time.Hour),
		})
		c.Header("Content-Disposition", `attachment; filename="event.ics"`)
		c.Data(http.StatusOK, "text/calendar; charset=utf-8", ics)
	})
	check(r.Run("127.0.0.1:8175"))
}
