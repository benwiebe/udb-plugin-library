package render

import (
	"image"
	"testing"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

func TestLineOrigin(t *testing.T) {
	bounds := image.Rect(10, 20, 30, 32)
	advance := fixed.I(6) + 32
	metrics := font.Metrics{Ascent: fixed.I(4), Descent: fixed.I(2), Height: fixed.I(6)}
	for _, tt := range []struct {
		h    HorizontalAlignment
		v    VerticalAlignment
		want fixed.Point26_6
	}{
		{AlignLeft, AlignTop, fixed.P(10, 24)},
		{AlignCenter, AlignMiddle, fixed.P(16, 27)},
		{AlignRight, AlignBottom, fixed.P(23, 30)},
	} {
		if got := LineOrigin(bounds, advance, metrics, tt.h, tt.v); got != tt.want {
			t.Errorf("LineOrigin(%v, %v) = %v, want %v", tt.h, tt.v, got, tt.want)
		}
	}
}
