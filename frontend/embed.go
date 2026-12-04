// Package frontend embeds the built web UI (npm run build writes frontend/dist).
package frontend

import "embed"

//go:embed all:dist
var Dist embed.FS
