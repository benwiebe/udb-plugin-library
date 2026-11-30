package render

import (
	"image"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

type HorizontalAlignment uint8

const (
	AlignCenter HorizontalAlignment = iota
	AlignLeft
	AlignRight
)

type VerticalAlignment uint8

const (
	AlignMiddle VerticalAlignment = iota
	AlignTop
	AlignBottom
)

// LineOrigin returns the baseline point for one line of text, aligned within
// bounds using the advance from font.MeasureString and the face's metrics.
// Placement uses whole pixels and leaves clipping to the caller.
func LineOrigin(bounds image.Rectangle, advance fixed.Int26_6, metrics font.Metrics, horizontal HorizontalAlignment, vertical VerticalAlignment) fixed.Point26_6 {
	width := advance.Ceil()
	x := bounds.Min.X + (bounds.Dx()-width)/2
	switch horizontal {
	case AlignLeft:
		x = bounds.Min.X
	case AlignRight:
		x = bounds.Max.X - width
	}

	ascent := metrics.Ascent.Ceil()
	y := bounds.Min.Y + (bounds.Dy()-metrics.Height.Ceil())/2 + ascent
	switch vertical {
	case AlignTop:
		y = bounds.Min.Y + ascent
	case AlignBottom:
		y = bounds.Max.Y - metrics.Descent.Ceil()
	}
	return fixed.P(x, y)
}
