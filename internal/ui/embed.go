// Package ui embeds HTML templates so runtime paths are not required.
package ui

import "embed"

//go:embed templates/*.html
var Files embed.FS
