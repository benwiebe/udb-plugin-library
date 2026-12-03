package fonts

import (
	"github.com/benwiebe/udb-plugin-library/fonts/montserrat"
	"github.com/benwiebe/udb-plugin-library/fonts/pixelifysans"
	"github.com/benwiebe/udb-plugin-library/fonts/silkscreen"
	"github.com/benwiebe/udb-plugin-library/fonts/vt323"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
)

// UdbFonts provides the original outline and pixel font helpers.
type UdbFonts struct{}

var udbFonts UdbFonts

// GetUdbFonts returns the shared font helpers.
func GetUdbFonts() *UdbFonts { return &udbFonts }

// VT323 returns the outline font for small, terminal-style text.
func (f *UdbFonts) VT323() *truetype.Font { return vt323.Font() }

// PixelifySans returns the Pixelify Sans regular outline font.
func (f *UdbFonts) PixelifySans() *truetype.Font { return pixelifysans.Regular() }

// Silkscreen returns the Silkscreen regular outline font.
func (f *UdbFonts) Silkscreen() *truetype.Font { return silkscreen.Regular() }

// Montserrat returns the Montserrat Medium outline font.
func (f *UdbFonts) Montserrat() *truetype.Font { return montserrat.Font() }

// FontForSize selects VT323 through size 18 and Montserrat for larger sizes.
func (f *UdbFonts) FontForSize(size int) *truetype.Font {
	if size <= 18 {
		return f.VT323()
	}
	return f.Montserrat()
}

// PixelFace selects a built-in bitmap or bold outline face using opts.Style.
func (f *UdbFonts) PixelFace(opts PixelFaceOptions) font.Face {
	switch opts.Style {
	case PixelFontSilkscreenBold:
		return silkscreen.BoldFace(opts.Scale, opts.LetterSpacing)
	case PixelFontPixelifySansBold:
		return pixelifysans.BoldFace(opts.Scale, opts.LetterSpacing)
	default:
		return BitmapFace(opts)
	}
}

// FitPixelFace fits a built-in bitmap or bold outline face within the bounds.
func (f *UdbFonts) FitPixelFace(text string, maxWidth, maxHeight int, style PixelFontStyle) font.Face {
	switch style {
	case PixelFontSilkscreenBold:
		return silkscreen.FitBoldFace(text, maxWidth, maxHeight)
	case PixelFontPixelifySansBold:
		return pixelifysans.FitBoldFace(text, maxWidth, maxHeight)
	default:
		return FitBitmapFace(text, maxWidth, maxHeight, style)
	}
}
