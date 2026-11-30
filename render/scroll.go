// Package render provides drawing helpers for low-resolution UDB boards.
package render

import (
	"image"
	"image/draw"
	"time"
)

// HorizontalScroll describes a leftward scroll that moves PixelsPerStep pixels
// every StepInterval. Both values must be positive for the content to move.
// Positions depend on elapsed time, so repeated renders at the same time agree.
type HorizontalScroll struct {
	StepInterval  time.Duration
	PixelsPerStep int
}

// TickerX returns the left edge of a row relative to the viewport. The row
// enters from the right and starts again after leaving the left edge.
func (s HorizontalScroll) TickerX(elapsed time.Duration, viewportWidth, rowWidth int) int {
	if elapsed <= 0 || viewportWidth <= 0 || rowWidth <= 0 || s.StepInterval <= 0 || s.PixelsPerStep <= 0 {
		return viewportWidth
	}

	distance := uint(viewportWidth) + uint(rowWidth)
	pixels := uint(s.PixelsPerStep)
	stepsPerPass := (distance-1)/pixels + 1
	steps := uint64(elapsed/s.StepInterval) % uint64(stepsPerPass)
	progress := uint(steps) * pixels
	if progress <= uint(viewportWidth) {
		return viewportWidth - int(progress)
	}
	return -int(progress - uint(viewportWidth))
}

// OverflowX returns the left edge of a row relative to the viewport. A row that
// fits stays at zero. A wider row starts at zero, scrolls until its right edge is
// visible, and jumps back to zero. It pauses at each end, holding the last
// position for at least one step interval.
func (s HorizontalScroll) OverflowX(elapsed time.Duration, viewportWidth, rowWidth int, pause time.Duration) int {
	if elapsed <= 0 || viewportWidth <= 0 || rowWidth <= viewportWidth || s.StepInterval <= 0 || s.PixelsPerStep <= 0 {
		return 0
	}

	pause = max(0, pause)
	endPause := max(pause, s.StepInterval)
	distance := rowWidth - viewportWidth
	travelSteps := time.Duration((distance-1)/s.PixelsPerStep + 1)
	phase := elapsed
	// Only calculate the cycle length if a full cycle fits within elapsed.
	if pause <= elapsed && endPause <= elapsed-pause && travelSteps <= (elapsed-pause-endPause)/s.StepInterval {
		phase %= pause + endPause + travelSteps*s.StepInterval
	}
	if phase <= pause {
		return 0
	}
	steps := (phase - pause) / s.StepInterval
	if steps >= travelSteps {
		return -distance
	}
	return -int(steps) * s.PixelsPerStep
}

// DrawRow composites a rendered row at x relative to the viewport's left edge
// and clips it to the viewport. The top of the row aligns with the viewport top.
func DrawRow(dst draw.Image, viewport image.Rectangle, row image.Image, x int) {
	rowBounds := row.Bounds()
	placed := rowBounds.Sub(rowBounds.Min).Add(viewport.Min.Add(image.Pt(x, 0)))
	visible := placed.Intersect(viewport)
	if visible.Empty() {
		return
	}
	src := rowBounds.Min.Add(visible.Min.Sub(placed.Min))
	draw.Draw(dst, visible, row, src, draw.Over)
}
