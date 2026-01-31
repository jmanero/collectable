package templates

import (
	"bytes"
	"html/template"
	"mime"
	"net/http"
	"path"
	"strconv"

	"github.com/jmanero/collectable/assets"
)

// Templates contains a parsed html/template tree from embedded assets
var Templates *template.Template

func init() {
	Templates = template.Must(
		template.New("").
			Funcs(TemplateFuncs).
			ParseFS(assets.Embedded, "templates/*.*", "templates/**/*.*"),
	)
}

// Render executes a template and writes its output to an http.ResponseWriter
func Render(wr http.ResponseWriter, name string, data any) {
	var buf bytes.Buffer

	err := Templates.ExecuteTemplate(&buf, name, data)
	if err != nil {
		panic(err)
	}

	wr.Header().Add("Content-Length", strconv.FormatInt(int64(buf.Len()), 10))

	// try to derive a content-type header value from the template's extension
	if ct := mime.TypeByExtension(path.Ext(name)); len(ct) > 0 {
		wr.Header().Add("Content-Type", ct)
	}

	wr.WriteHeader(http.StatusOK)

	_, err = buf.WriteTo(wr)
	if err != nil {
		panic(err)
	}
}
