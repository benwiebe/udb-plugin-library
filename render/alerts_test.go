package render

import (
	"image"
	"testing"
	"time"

	"github.com/benwiebe/udb-plugin-library/types"
)

func TestIntroThenDetails(t *testing.T) {
	first, second, details := image.NewGray(image.Rect(0, 0, 1, 1)), image.NewGray(image.Rect(0, 0, 1, 1)), image.NewGray(image.Rect(0, 0, 1, 1))
	intro := types.Animation{
		{Img: first, Duration: time.Second},
		{Img: second, Duration: time.Second},
	}
	var detailsContext types.RenderContext
	render := IntroThenDetails(intro, func(ctx types.RenderContext) types.AnimationFrame {
		detailsContext = ctx
		return StillAlert(details)(ctx)
	}, 4*time.Second)
	for _, tc := range []struct {
		name            string
		slot, elapsed   time.Duration
		image           image.Image
		hold            time.Duration
		detailsDuration time.Duration
		detailsElapsed  time.Duration
	}{
		{"first frame", 8 * time.Second, 0, first, time.Second, 0, 0},
		{"late intro frame", 8 * time.Second, 1500 * time.Millisecond, second, 500 * time.Millisecond, 0, 0},
		{"details after intro", 8 * time.Second, 2 * time.Second, details, 6 * time.Second, 6 * time.Second, 0},
		{"shortened intro", 5500 * time.Millisecond, time.Second, second, 500 * time.Millisecond, 0, 0},
		{"phase relative timing", 5 * time.Second, 2 * time.Second, details, 3 * time.Second, 4 * time.Second, time.Second},
		{"slot shorter than details", 3 * time.Second, 0, details, 3 * time.Second, 3 * time.Second, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			frame := render(types.RenderContext{Now: now, Elapsed: tc.elapsed, SlotDuration: tc.slot})
			if frame.Img != tc.image || frame.Duration != tc.hold {
				t.Fatalf("got frame %p held for %v, want %p held for %v", frame.Img, frame.Duration, tc.image, tc.hold)
			}
			if frame.Img == details {
				want := types.RenderContext{Now: now, Elapsed: tc.detailsElapsed, SlotDuration: tc.detailsDuration}
				if detailsContext != want {
					t.Fatalf("got details timing %+v, want %+v", detailsContext, want)
				}
			}
		})
	}
}
