// Package notoemoji provides the Noto Emoji outline font.
package notoemoji

import (
	_ "embed"

	"github.com/benwiebe/udb-plugin-library/fonts/internal/fontdata"
	"golang.org/x/image/font/opentype"
)

//go:embed NotoEmoji.ttf
var regularData []byte

var regularFont fontdata.Cache[opentype.Font]

// Font returns the parsed Noto Emoji font at its regular weight.
// The outline glyphs can be drawn in any foreground color.
func Font() *opentype.Font {
	return regularFont.Load(regularData, opentype.Parse)
}
