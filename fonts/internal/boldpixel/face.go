package boldpixel

import (
	"image"
	"image/color"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Face rasterizes the outline at the base size and scales the resulting pixels.
func Face(parsed *opentype.Font, size float64, scale, letterSpacing int) font.Face {
	if scale < 1 {
		scale = 1
	}
	base, err := opentype.NewFace(parsed, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		panic(err)
	}
	if letterSpacing < 0 {
		letterSpacing = 0
	}
	return &scaledFace{base: base, scale: scale, letterSpacing: letterSpacing}
}

// FitFace fits the largest integer scale, returning scale 1 if none fits.
func FitFace(parsed *opentype.Font, size float64, text string, maxWidth, maxHeight int) font.Face {
	var best font.Face
	for scale := 1; scale <= maxHeight; scale++ {
		face := Face(parsed, size, scale, 0)
		if face.Metrics().Height.Ceil() > maxHeight || font.MeasureString(face, text).Ceil() > maxWidth {
			face.Close()
			break
		}
		if best != nil {
			best.Close()
		}
		best = face
	}
	if best != nil {
		return best
	}
	return Face(parsed, size, 1, 0)
}

type scaledFace struct {
	base          font.Face
	scale         int
	letterSpacing int
}

func (f *scaledFace) Glyph(dot fixed.Point26_6, r rune) (image.Rectangle, image.Image, image.Point, fixed.Int26_6, bool) {
	bounds, mask, maskp, advance, ok := f.base.Glyph(fixed.Point26_6{}, r)
	if !ok {
		return image.Rectangle{}, nil, image.Point{}, 0, false
	}
	width, height := bounds.Dx(), bounds.Dy()
	scaledMask := image.NewAlpha(image.Rect(0, 0, width*f.scale, height*f.scale))
	if mask != nil {
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				alpha := color.AlphaModel.Convert(mask.At(maskp.X+x, maskp.Y+y)).(color.Alpha).A
				if alpha < 128 {
					continue
				}
				for sy := y * f.scale; sy < (y+1)*f.scale; sy++ {
					for sx := x * f.scale; sx < (x+1)*f.scale; sx++ {
						scaledMask.SetAlpha(sx, sy, color.Alpha{A: 255})
					}
				}
			}
		}
	}
	x, y := dot.X.Ceil(), dot.Y.Ceil()
	scaledBounds := image.Rect(
		x+bounds.Min.X*f.scale,
		y+bounds.Min.Y*f.scale,
		x+bounds.Max.X*f.scale,
		y+bounds.Max.Y*f.scale,
	)
	return scaledBounds, scaledMask, image.Point{}, advance*f.fixedScale() + fixed.I(f.letterSpacing*f.scale), true
}

func (f *scaledFace) GlyphBounds(r rune) (fixed.Rectangle26_6, fixed.Int26_6, bool) {
	bounds, advance, ok := f.base.GlyphBounds(r)
	if !ok {
		return fixed.Rectangle26_6{}, 0, false
	}
	scale := f.fixedScale()
	return fixed.Rectangle26_6{
		Min: fixed.Point26_6{X: bounds.Min.X * scale, Y: bounds.Min.Y * scale},
		Max: fixed.Point26_6{X: bounds.Max.X * scale, Y: bounds.Max.Y * scale},
	}, advance*scale + fixed.I(f.letterSpacing*f.scale), true
}

func (f *scaledFace) GlyphAdvance(r rune) (fixed.Int26_6, bool) {
	advance, ok := f.base.GlyphAdvance(r)
	return advance*f.fixedScale() + fixed.I(f.letterSpacing*f.scale), ok
}

func (f *scaledFace) Kern(r0, r1 rune) fixed.Int26_6 {
	return f.base.Kern(r0, r1) * f.fixedScale()
}

func (f *scaledFace) Metrics() font.Metrics {
	metrics := f.base.Metrics()
	scale := f.fixedScale()
	metrics.Height *= scale
	metrics.Ascent *= scale
	metrics.Descent *= scale
	metrics.XHeight *= scale
	metrics.CapHeight *= scale
	metrics.CaretSlope.X *= f.scale
	metrics.CaretSlope.Y *= f.scale
	return metrics
}

func (f *scaledFace) fixedScale() fixed.Int26_6 {
	return fixed.Int26_6(f.scale)
}

func (f *scaledFace) Close() error { return f.base.Close() }
