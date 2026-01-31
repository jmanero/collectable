package app

import (
	"net/http"

	"github.com/jmanero/collectable/assets"
	"github.com/jmanero/collectable/pkg/templates"
)

func init() {
	Router.HandleFunc("GET /", func(wr http.ResponseWriter, req *http.Request) {
		templates.Render(wr, "index.html", nil)
	})

	Router.Handle("GET /static/", http.FileServer(http.FS(assets.Embedded)))
}
