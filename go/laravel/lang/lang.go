// Package lang embeds the translations of the application.
package lang

import "embed"

//go:embed *.json
var Files embed.FS
