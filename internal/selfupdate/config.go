// Package selfupdate connects the app window and Settings to one release service.
package selfupdate

import (
	_ "embed"
	"strings"

	"github.com/xmhrnx/giode/autoupdate"
	controls "github.com/xmhrnx/giode/autoupdate/controls/legacy"
)

//go:embed release.txt
var tag string

var Updates = controls.New(autoupdate.Config{
	Repo: "touchup", Name: "TouchUp", Version: strings.TrimSpace(tag),
}, "TouchUp")
