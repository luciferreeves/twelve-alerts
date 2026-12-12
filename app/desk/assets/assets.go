package assets

import "embed"

//go:embed *.css *.js *.svg
var Files embed.FS
