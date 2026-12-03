// Package notosanssymbols2 provides the Noto Sans Symbols 2 outline font.
package notosanssymbols2

import (
	_ "embed"

	"github.com/benwiebe/udb-plugin-library/fonts/internal/fontdata"
	"golang.org/x/image/font/opentype"
)

//go:embed NotoSansSymbols2-Regular.ttf
var regularData []byte

var regularFont fontdata.Cache[opentype.Font]

// Font returns the parsed Noto Sans Symbols 2 font at its regular weight.
func Font() *opentype.Font {
	return regularFont.Load(regularData, opentype.Parse)
}
