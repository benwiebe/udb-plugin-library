// Package vt323 provides the VT323 font.
package vt323

import (
	_ "embed"

	"github.com/benwiebe/udb-plugin-library/fonts/internal/fontdata"
	"github.com/golang/freetype/truetype"
)

//go:embed VT323-Regular.ttf
var regularData []byte

var regularFont fontdata.Cache[truetype.Font]

// Font returns the parsed VT323 outline font.
func Font() *truetype.Font {
	return regularFont.Load(regularData, truetype.Parse)
}
