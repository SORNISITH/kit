package kit

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
)

// Text [Public]: cleans what a person wrote in a form, an error when it has more than most letters.
func Text(text string, most int) (string, error) {
	text = strings.TrimSpace(strings.NewReplacer("\x00", "", "\r\n", "\n").Replace(strings.ToValidUTF8(text, "")))
	if len([]rune(text)) > most {
		return text, fmt.Errorf("%d characters at most", most)
	}
	return text, nil
}

// Email [Public]: " user@example.com " -> "user@example.com", checks the format only.
func Email(text string) (string, error) {
	text = strings.TrimSpace(text)
	if address, err := mail.ParseAddress(text); err != nil || address.Address != text || len(text) > 254 {
		return "", errors.New("wrong email")
	}
	return text, nil
}

// Link [Public]: accepts only a full link with https://.
func Link(text string) (string, error) {
	text = strings.TrimSpace(text)
	if link, err := url.Parse(text); err != nil || link.Scheme != "https" || link.Host == "" {
		return "", errors.New("the link starts with https://")
	}
	return text, nil
}

// Cell [Public]: a text for a CSV or Excel file that never runs as a formula.
func Cell(text string) string {
	if text != "" && strings.ContainsAny(text[:1], "=+-@\t\r") {
		return "'" + text
	}
	return text
}

// Local [Public]: reports if the visitor sits at this computer, for pages that only the developer may open.
func Local(r *http.Request) bool {
	// a proxy in front makes every visitor look local
	for _, name := range []string{"X-Forwarded-For", "X-Real-IP", "Forwarded", "CF-Connecting-IP"} {
		if r.Header.Get(name) != "" {
			return false
		}
	}
	loopback := func(address string) bool {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			host = strings.Trim(address, "[]")
		}
		ip := net.ParseIP(host)
		return host == "localhost" || ip != nil && ip.IsLoopback()
	}
	return loopback(r.RemoteAddr) && loopback(r.Host)
}
