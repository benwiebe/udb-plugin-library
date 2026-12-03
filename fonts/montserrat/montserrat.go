// Package montserrat provides the Montserrat Medium font.
package montserrat

import (
	_ "embed"

	"github.com/benwiebe/udb-plugin-library/fonts/internal/fontdata"
	"github.com/golang/freetype/truetype"
)

//go:embed Montserrat-Medium.ttf
var regularData []byte

var regularFont fontdata.Cache[truetype.Font]

// Font returns the parsed Montserrat Medium outline font.
func Font() *truetype.Font {
	return regularFont.Load(regularData, truetype.Parse)
}
