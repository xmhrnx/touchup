// Package selfupdate connects published builds to their GitHub releases.
package selfupdate

import (
	_ "embed"
	"strings"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/autoupdate"
)

// The release workflow records the exact tag, including any fourth
// component. Local builds must never overwrite a developer's executable.
//
//go:embed release.txt
var tag string

func Config(app *giode.App) autoupdate.Config {
	return autoupdate.Config{
		Repo: "touchup", Name: "TouchUp", Version: strings.TrimSpace(tag),
		Notify: func(message string) { _ = app.Notify("TouchUp", message) },
	}
}
