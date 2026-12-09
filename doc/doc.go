// Package doc holds gungen's sample config files. Gungen writes them to
// the user's config directory when they are missing.
package doc

import _ "embed"

// Settings is the sample gungen.conf.
//
//go:embed gungen.conf
var Settings []byte

// Input is the sample input.conf.
//
//go:embed input.conf
var Input []byte
