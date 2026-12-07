package render

import (
	"image"
	"math"
	"time"

	"github.com/benwiebe/udb-plugin-library/types"
)

// StillAlert holds an image for the rest of its visit or details phase.
func StillAlert(img image.Image) types.AlertRenderer {
	return func(ctx types.RenderContext) types.AnimationFrame {
		return types.AnimationFrame{Img: img, Duration: ctx.SlotDuration - ctx.Elapsed}
	}
}

// IntroThenDetails plays the intro frames once, then renders details for the
// remaining slot. Use one frame for a still intro. Reserve minDetails to shorten
// or skip the intro when the slot is short. The details renderer receives timing
// relative to its phase.
func IntroThenDetails(intro types.Animation, details types.AlertRenderer, minDetails time.Duration) types.AlertRenderer {
	var introDuration time.Duration
	for _, frame := range intro {
		introDuration += min(max(0, frame.Duration), math.MaxInt64-introDuration)
	}
	return func(ctx types.RenderContext) types.AnimationFrame {
		availableIntro := max(0, ctx.SlotDuration-max(0, minDetails))
		detailsStart := min(introDuration, availableIntro)
		if ctx.Elapsed < detailsStart {
			elapsed := ctx.Elapsed
			for _, frame := range intro {
				duration := max(0, frame.Duration)
				if elapsed < duration {
					frame.Duration = min(duration-elapsed, detailsStart-ctx.Elapsed)
					return frame
				}
				elapsed -= duration
			}
		}
		ctx.Elapsed -= detailsStart
		ctx.SlotDuration -= detailsStart
		return details(ctx)
	}
}
