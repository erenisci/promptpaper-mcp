// Package guide embeds the authoring guide that Claude reads before building a wallpaper.
package guide

import _ "embed"

//go:embed guide.md
var Text string
