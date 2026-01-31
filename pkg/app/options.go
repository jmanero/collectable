package app

import (
	"net/http"
	"os"
	"time"

	"github.com/jmanero/collectable/pkg/util"
)

// Configuration options
var (
	// Root path for application database and asset storage
	Root = util.Options(os.Getenv("COLLECTABLE_ROOT"), ".")
	// Listen address for HTTP service
	Listen = util.Options(os.Getenv("COLLECTABLE_LISTEN"), "127.0.0.1:9260")

	// HTTP server options
	ReadTimeout       = util.Options(util.DurationEnv("COLLECTABLE_HTTP_READ_TIME"), time.Minute)
	ReadHeaderTimeout = util.Options(util.DurationEnv("COLLECTABLE_HTTP_HEADER_TIME"), time.Second)
	WriteTimeout      = util.Options(util.DurationEnv("COLLECTABLE_HTTP_WRITE_TIME"), 10*time.Second)
	IdleTimeout       = util.Options(util.DurationEnv("COLLECTABLE_HTTP_IDLE_TIME"), time.Minute)
	MaxHeaderBytes    = util.Options(util.IntEnv("COLLECTABLE_HTTP_MAX_HEADER"), int(http.DefaultMaxHeaderBytes))
)
