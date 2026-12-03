package fonts_test

import (
	"testing"

	"github.com/benwiebe/udb-plugin-library/fonts/notoemoji"
	"github.com/benwiebe/udb-plugin-library/fonts/notosanssymbols"
	"github.com/benwiebe/udb-plugin-library/fonts/notosanssymbols2"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

func TestNotoFontsRenderGlyphs(t *testing.T) {
	tests := []struct {
		name string
		font func() *opentype.Font
		text string
	}{
		{"Noto Sans Symbols", notosanssymbols.Font, "⚖"},
		{"Noto Sans Symbols 2", notosanssymbols2.Font, "☀⛅"},
		{"Noto Emoji", notoemoji.Font, "☀⛅🌙😀"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			face, err := opentype.NewFace(tt.font(), &opentype.FaceOptions{Size: 14, DPI: 72})
			if err != nil {
				t.Fatal(err)
			}
			defer face.Close()

			for _, r := range tt.text {
				bounds, mask, _, advance, ok := face.Glyph(fixed.Point26_6{}, r)
				if !ok || bounds.Empty() || mask == nil || advance <= 0 {
					t.Errorf("glyph %q did not render with positive bounds and advance", r)
				}
			}
		})
	}
}
