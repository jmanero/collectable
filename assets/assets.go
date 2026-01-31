package assets

import (
	"embed"
)

// Embedded assets
//
//go:embed migrations static templates
var Embedded embed.FS
