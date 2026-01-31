package templates_test

import (
	"bytes"
	"html/template"
	"testing"
	"time"

	"github.com/jmanero/collectable/pkg/templates"
	"github.com/stretchr/testify/assert"
)

func TestTemplates(t *testing.T) {
	testdata := template.Must(template.New("").Funcs(templates.TemplateFuncs).ParseGlob("testdata/*.tmpl"))

	var buf bytes.Buffer

	t.Run("format", func(t *testing.T) {
		buf.Reset()
		err := testdata.ExecuteTemplate(&buf, "format.tmpl", nil)

		assert.NoError(t, err)
		t.Log(buf.String())
	})

	t.Run("plural", func(t *testing.T) {
		buf.Reset()
		err := testdata.ExecuteTemplate(&buf, "plural.tmpl", nil)

		assert.NoError(t, err)
		t.Log(buf.String())
	})

	t.Run("about", func(t *testing.T) {
		buf.Reset()

		err := testdata.ExecuteTemplate(&buf, "about.tmpl", []float64{-123.54, -123.45, 0.123, 0, 1.234, 12345678.90})

		assert.NoError(t, err)
		t.Log(buf.String())
	})

	t.Run("interval", func(t *testing.T) {
		buf.Reset()

		var durs []time.Duration
		durs = append(durs, 42*time.Millisecond)
		durs = append(durs, (42*time.Millisecond)+time.Second)
		durs = append(durs, (42*time.Millisecond)+time.Second+(45*time.Minute))
		durs = append(durs, (42*time.Millisecond)+time.Second+(45*time.Minute)+time.Hour)
		durs = append(durs, (42*time.Millisecond)+time.Second+(45*time.Minute)+time.Hour+(190*templates.Day))
		durs = append(durs, (42*time.Millisecond)+time.Second+(45*time.Minute)+time.Hour+(190*templates.Day)+(5*templates.Year))

		err := testdata.ExecuteTemplate(&buf, "interval.tmpl", durs)

		assert.NoError(t, err)
		t.Log(buf.String())
	})

	t.Run("ago", func(t *testing.T) {
		buf.Reset()

		now := time.Now()

		var durs []time.Time
		durs = append(durs, now.Add((-42*time.Millisecond)-time.Second-(45*time.Minute)))
		durs = append(durs, now.Add((-42*time.Millisecond)-time.Second))
		durs = append(durs, now)
		durs = append(durs, now.Add(42*time.Millisecond))
		durs = append(durs, now.Add((42*time.Millisecond)+time.Second))
		durs = append(durs, now.Add((42*time.Millisecond)+time.Second+(45*time.Minute)))
		durs = append(durs, now.Add((42*time.Millisecond)+time.Second+(45*time.Minute)+time.Hour))
		durs = append(durs, now.Add((42*time.Millisecond)+time.Second+(45*time.Minute)+time.Hour+(190*templates.Day)))
		durs = append(durs, now.Add((42*time.Millisecond)+time.Second+(45*time.Minute)+time.Hour+(190*templates.Day)+(5*templates.Year)))

		err := testdata.ExecuteTemplate(&buf, "ago.tmpl", durs)

		assert.NoError(t, err)
		t.Log(buf.String())
	})
}
