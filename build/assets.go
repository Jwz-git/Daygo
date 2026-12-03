//go:build daygo_desktop

// Package build embeds the shared desktop application icon.
package build

import _ "embed"

//go:embed appicon.png
var AppIcon []byte
