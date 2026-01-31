package templates

import (
	"bytes"
	"fmt"
	"html/template"
	"math"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"time"
	"unicode"

	"golang.org/x/exp/constraints"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// Extended time.Duration constants
const (
	Day  = 24 * time.Hour
	Year = 365 * Day
)

var (
	buildinfo = "(build information)"
	hostinfo  = "(host information)"
	version   = "(package version)"
)

// Printer provides localized numeric formatting
var Printer = message.NewPrinter(language.English)

// TemplateFuncs contains helper functions for template pipelines
var TemplateFuncs = template.FuncMap{
	"about":    about,
	"ago":      ago,
	"format":   format,
	"html":     func(s string) template.HTML { return template.HTML(s) },
	"indent":   indent,
	"embed":    embed,
	"interval": interval,
	"join":     func(sep string, elems []string) string { return strings.Join(elems, sep) },
	"lower":    strings.ToLower,
	"now":      time.Now,
	"plural":   pluralize[int64],
	"round":    round[int64],
	"since":    time.Since,
	"slugify":  slugify,
	"until":    time.Until,
	"upper":    strings.ToUpper,
	"yes":      yes,
	"version":  func() string { return version },
	"build":    func() string { return buildinfo },
	"host":     func() string { return hostinfo },
}

func init() {
	hostname, _ := os.Hostname()
	if len(hostname) != 0 {
		hostinfo = fmt.Sprintf("%s (%s/%s)", hostname, runtime.GOOS, runtime.GOARCH)
	}

	if bi, ok := debug.ReadBuildInfo(); ok {
		version = bi.Main.Version
		buildinfo = bi.GoVersion

		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs", "vcs.revision", "vcs.time", "vcs.modified":
				buildinfo += s.Key + ":" + s.Value + " "
			}
		}
	}
}

func round[T constraints.Integer](value, unit T) T {
	return T(math.Round(float64(value) / float64(unit)))
}

func about(singular, plural string, value float64) string {
	rounded := int64(math.Round(value))
	return format("about %d %s", rounded, pluralize(singular, plural, rounded))
}

func interval(dur time.Duration) string {
	switch {
	case dur >= Year:
		dur = round(dur, Year)
		return format("%d %s", dur, pluralize("year", "years", dur))
	case dur >= Day:
		dur = round(dur, Day)
		return format("%d %s", dur, pluralize("day", "days", dur))
	case dur >= time.Hour:
		dur = round(dur, time.Hour)
		return format("%d %s", dur, pluralize("hour", "hours", dur))
	case dur >= time.Minute:
		dur = round(dur, time.Minute)
		return format("%d %s", dur, pluralize("minute", "minutes", dur))
	case dur >= time.Second:
		dur = round(dur, time.Second)
		return format("%d %s", dur, pluralize("second", "seconds", dur))
	default:
		return "less than 1 second"
	}
}

func ago(t time.Time) string {
	dur := time.Since(t)
	switch {
	case dur > 0:
		// 23 minutes ago
		return interval(dur) + " ago"
	case dur < 0:
		// in 23 minutes
		return "in " + interval(dur.Abs())
	default:
		return "now"
	}
}

func pluralize[T constraints.Integer](singular, plural string, count T) string {
	if count == 1 {
		return singular
	}

	return plural
}

func slugify(s string) string {
	var buf bytes.Buffer

	for _, r := range s {
		switch {
		case r > unicode.MaxASCII:
			continue
		case unicode.IsLetter(r):
			buf.WriteRune(unicode.ToLower(r))
		case unicode.IsDigit(r), r == '_', r == '-':
			buf.WriteRune(r)
		case unicode.IsSpace(r):
			buf.WriteRune('-')
		}
	}

	return buf.String()
}

func format(layout string, value ...any) string {
	if t, is := value[0].(time.Time); is && len(value) == 1 {
		// Special case: format a Time
		return t.Format(layout)
	}

	return Printer.Sprintf(layout, value...)
}

func yes(value bool) string {
	if value {
		return Printer.Sprint("Yes")
	}

	return Printer.Sprint("No")
}

func indent(spaces int, content string) string {
	prefix := strings.Repeat(" ", spaces)
	var out bytes.Buffer

	for line := range strings.Lines(content) {
		out.WriteString(prefix)
		out.WriteString(line)
	}

	return out.String()
}

func embed(name string, spaces int, data any) (template.HTML, error) {
	var buf bytes.Buffer
	err := Templates.ExecuteTemplate(&buf, name, data)
	if err != nil {
		return "", err
	}

	return template.HTML(indent(spaces, buf.String())), nil
}
