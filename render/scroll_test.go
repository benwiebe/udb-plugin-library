package render

import (
	"image"
	"image/color"
	"testing"
	"time"
)

func TestTickerX(t *testing.T) {
	scroll := HorizontalScroll{StepInterval: 10 * time.Millisecond, PixelsPerStep: 2}
	for _, tt := range []struct {
		elapsed time.Duration
		want    int
	}{
		{0, 5},
		{9 * time.Millisecond, 5},
		{10 * time.Millisecond, 3},
		{40 * time.Millisecond, -3},
		{50 * time.Millisecond, 5},
		{60 * time.Millisecond, 3},
	} {
		if got := scroll.TickerX(tt.elapsed, 5, 4); got != tt.want {
			t.Errorf("TickerX(%s) = %d, want %d", tt.elapsed, got, tt.want)
		}
	}
}

func TestOverflowX(t *testing.T) {
	scroll := HorizontalScroll{StepInterval: 100 * time.Millisecond, PixelsPerStep: 2}
	pause := time.Second
	for _, tt := range []struct {
		elapsed time.Duration
		want    int
	}{
		{0, 0},
		{pause + 99*time.Millisecond, 0},
		{pause + 100*time.Millisecond, -2},
		{pause + 200*time.Millisecond, -3},
		{2*pause + 199*time.Millisecond, -3},
		{2*pause + 200*time.Millisecond, 0},
	} {
		if got := scroll.OverflowX(tt.elapsed, 5, 8, pause); got != tt.want {
			t.Errorf("OverflowX(%s) = %d, want %d", tt.elapsed, got, tt.want)
		}
	}

	if got := scroll.OverflowX(2*scroll.StepInterval, 5, 8, 0); got != -3 {
		t.Errorf("without a pause, got %d at the end of travel, want -3", got)
	}
	if got := scroll.OverflowX(pause+scroll.StepInterval, 5, 5, pause); got != 0 {
		t.Errorf("row that fits moved to %d", got)
	}
}

func TestDrawRowClipsAndKeepsSourceOrigin(t *testing.T) {
	row := image.NewRGBA(image.Rect(10, 20, 14, 22))
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	row.SetRGBA(11, 20, red)
	row.SetRGBA(13, 20, blue)
	row.SetRGBA(11, 21, blue)

	dst := image.NewRGBA(image.Rect(1, 1, 8, 8))
	viewport := image.Rect(2, 3, 4, 4)
	DrawRow(dst, viewport, row, viewport.Dx())
	if got := dst.RGBAAt(3, 3); got != (color.RGBA{}) {
		t.Errorf("row at the right edge spilled into the viewport: %v", got)
	}
	DrawRow(dst, viewport, row, -1)
	if got := dst.RGBAAt(2, 3); got != red {
		t.Errorf("first visible pixel = %v, want %v", got, red)
	}
	for _, p := range []image.Point{image.Pt(3, 3), image.Pt(4, 3), image.Pt(2, 4)} {
		if got := dst.RGBAAt(p.X, p.Y); got != (color.RGBA{}) {
			t.Errorf("unexpected pixel at %v: %v", p, got)
		}
	}
}
