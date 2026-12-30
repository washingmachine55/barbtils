package version

import (
	_ "embed"
	"strings"
)

//go:embed VERSION
var rawVersion string

var CurrentVersion = strings.TrimSpace(rawVersion)
