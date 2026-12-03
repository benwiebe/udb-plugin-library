// Package pixelifysans provides the Pixelify Sans font.
package pixelifysans

import (
	_ "embed"

	"github.com/benwiebe/udb-plugin-library/fonts/internal/boldpixel"
	"github.com/benwiebe/udb-plugin-library/fonts/internal/fontdata"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

//go:embed PixelifySans-Regular.ttf
var regularData []byte

var regularFont fontdata.Cache[truetype.Font]

// Regular returns the parsed Pixelify Sans outline font.
func Regular() *truetype.Font {
	return regularFont.Load(regularData, truetype.Parse)
}

//go:embed PixelifySans-Bold.ttf
var boldData []byte

var boldFont fontdata.Cache[opentype.Font]

// BoldFace returns a hard-edged face with integer scaling. Letter spacing is
// measured in unscaled pixels, and negative spacing uses the font default.
func BoldFace(scale, letterSpacing int) font.Face {
	return boldpixel.Face(boldFont.Load(boldData, opentype.Parse), 10, scale, letterSpacing)
}

// FitBoldFace returns the largest integer-scaled face that fits the text.
// It returns a scale-1 face if no scale fits.
func FitBoldFace(text string, maxWidth, maxHeight int) font.Face {
	return boldpixel.FitFace(boldFont.Load(boldData, opentype.Parse), 10, text, maxWidth, maxHeight)
}
