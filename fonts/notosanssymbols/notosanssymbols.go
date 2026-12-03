// Package notosanssymbols provides the Noto Sans Symbols outline font.
package notosanssymbols

import (
	_ "embed"

	"github.com/benwiebe/udb-plugin-library/fonts/internal/fontdata"
	"golang.org/x/image/font/opentype"
)

//go:embed NotoSansSymbols.ttf
var regularData []byte

var regularFont fontdata.Cache[opentype.Font]

// Font returns the parsed Noto Sans Symbols font at its regular weight.
func Font() *opentype.Font {
	return regularFont.Load(regularData, opentype.Parse)
}
