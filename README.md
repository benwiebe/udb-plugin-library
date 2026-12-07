# udb-plugin-library

Interface library for UDB (Universal Display Board) plugins. Import this in your plugin to get the type definitions required by `udb-core`.

## Key Interfaces

### Board

Boards render content to the display. Every board implements the base `Board` interface plus one of three render interfaces:

| Type | Interface | Render returns | Use when |
|------|-----------|---------------|----------|
| `BoardTypeStatic` | `StaticBoard` | `image.Image` | Fixed image; no updates while displayed |
| `BoardTypeAnimated` | `AnimatedBoard` | `[]AnimationFrame` | Pre-baked frame sequence |
| `BoardTypeDynamic` | `DynamicBoard` | `AnimationFrame` | Live-updating data (clocks, scores) |

`Init(config, datasource, dimensions)` is called once at startup. Boards should pre-compute any layout values that depend on display dimensions here. Static and animated `Render()` take no parameters.

`DynamicBoard.Render(ctx RenderContext)` is called repeatedly while the board is on screen. `ctx.Now` is the time the frame is rendered for (use it instead of `time.Now()`), `ctx.Elapsed` is the time since the current visit began (zero on each visit, not reset by datasource changes), and `ctx.SlotDuration` is the configured visit length, or zero if unlimited. The returned frame's `Duration` is measured from `ctx.Now`, so render time does not delay the next frame.

### Datasource

Datasources provide data to boards. `GetData() any` must always return immediately — it is called on the render path. Do the type assertion once in `Init()` and store the concrete type rather than asserting on every `Render()` call.

`Init(config)` is called after the datasource instance is constructed so it can parse its own JSON config. `Start(ctx)` is called at startup so datasources can launch background fetch goroutines. The goroutine should exit when `ctx` is cancelled. `DataChanged()` returns a channel the datasource can signal to trigger an immediate re-render; return `nil` for no push notifications.

Datasources may implement `types.SleepAwareDatasource` to reduce background work during scheduled off-hours. `SetSleeping` must be prompt, concurrency-safe and idempotent, including before `Start`. On wake, refresh promptly while respecting service rate limits.

### Optional scheduling facts

A datasource can implement `types.SchedulingDatasource` to expose named facts
that users can reference in board override rules. `SchedulingFields` declares
the catalog. Use `EnumValues` for an enum, `Numeric: true` for a finite
`float64`, and leave both unset for a boolean. Give numeric fields a `Unit`
when they have one. Use stable field names and document their meanings.

Publish `SchedulingFacts` from the same cached observations used by boards.
Return one consistent snapshot promptly and omit fields whose values are
unknown. Set each fact's `ValidUntil` from the observation that supports it.
A fact expires at that instant, even if no new data arrives. Keep returned maps
safe for concurrent readers.

### Alert boards and events

An alert-capable datasource implements `types.AlertDatasource` and declares the
event types it can publish. The runtime registers a `types.AlertPublisher`
before starting a configured source. Publish the original occurrence time,
expiry deadline, requested duration, and an optional JSON payload snapshot in
each `types.AlertEvent`.

Implement `UdbAlertBoardPlugin` to register alert board factories. Each
`types.AlertBoard` declares its compatible event type and uses
`PrepareAlert` to decode the event once and return a `types.AlertRenderer`.
Use `render.StillAlert` for a fixed image or `render.IntroThenDetails`
for a one-time intro followed by still or dynamic details.

## Fonts

The `fonts` package provides hard-edged bitmap faces for LED matrices and
other low-resolution displays. Starting in v0.11.0, use `BitmapFace` and
`FitBitmapFace` to build with the built-in bitmap glyphs only.

```go
face := fonts.FitBitmapFace("12:34", width, height, fonts.PixelFontAuto)
defer face.Close()
```

- `PixelFontAuto` fits 3×7 scoreboard numerals for numeric text and a 5×7
  dot-matrix face for labels. If that face exceeds the bounds at scale 1, it
  tries the 3×5 condensed face. `PixelFontStyleForTextBounds` exposes this
  choice, and `PixelFontStyleForText` selects from the text alone.
- `BitmapFace(PixelFaceOptions{Style: PixelFontCondensed, Scale: 2, LetterSpacing: -1})`
  creates an explicit face. Scale is an integer multiplier with a minimum of 1.
  A negative spacing value uses the font default, zero packs glyphs together,
  and a positive value adds unscaled pixels after each glyph. With
  `BitmapFace`, `PixelFontAuto` uses dot-matrix.
- `FitBitmapFace` uses default spacing and returns the largest integer scale
  that fits. An explicit built-in style keeps its font. If no scale fits,
  the returned face uses scale 1. Use `font.MeasureString` to check the width.
- Colon and space advances match for blinking text. The built-in text faces
  map ASCII lowercase to uppercase and use `?` for unsupported runes.

Import a font family directly to link only the faces you call. The font
data is parsed on first use.

| Package under `fonts/` | API |
|------------------------|-----|
| `vt323`, `montserrat` | `Font()` returns a `*truetype.Font`. |
| `silkscreen`, `pixelifysans` | `Regular()` returns a `*truetype.Font`. `BoldFace` and `FitBoldFace` provide mixed-case, hard-edged pixel faces. |
| `notosanssymbols`, `notosanssymbols2`, `notoemoji` | `Font()` returns a regular-weight `*opentype.Font` for `opentype.NewFace`. |

```go
face := silkscreen.FitBoldFace("Nn8:04", width, height)
defer face.Close()
```

The existing `GetUdbFonts()` methods remain available. Its `PixelFace` and
`FitPixelFace` methods link both bold fonts because their style argument can
select either at runtime. `FontForSize` links VT323 and Montserrat.

### Noto symbols and emoji

Noto Sans Symbols and Noto Sans Symbols 2 cover complementary sets of
Unicode symbols. Noto Sans Symbols 2 and Noto Emoji both provide weather
glyphs such as ☀, ⛅, ☁, 🌧, 🌨, ⛈, ❄, and 🌫. Noto Emoji also provides 🌙.
The Noto faces are monochrome outlines, so `font.Drawer.Src` sets the
foreground colour. With `font.Drawer`, pass the base runes directly, such
as `'☀'` or `'⛅'`. Emoji sequences that require shaping need a shaping engine.

```go
import (
	"github.com/benwiebe/udb-plugin-library/fonts/notosanssymbols2"
	"golang.org/x/image/font/opentype"
)

// Use the returned face with font.Drawer.
face, err := opentype.NewFace(notosanssymbols2.Font(), &opentype.FaceOptions{
	Size: 14,
	DPI:  72,
})
```

Each family directory contains its SIL Open Font License. The Noto binaries
come from Google Fonts revision `ea38d571f5afd617cab890d5e86377c75ced3e99`.
The `NotoSansSymbols.ttf` and `NotoEmoji.ttf` files are the upstream
`[wght]` files, with the filename simplified for embedding.
[Upstream font files and licenses](https://github.com/google/fonts/tree/ea38d571f5afd617cab890d5e86377c75ced3e99/ofl)

## Board rendering helpers

Import `github.com/benwiebe/udb-plugin-library/render` to place or scroll a
single row using Go's image and font APIs. These helpers are available starting
in v0.10.0.

- `LineOrigin` returns a baseline point for `font.Drawer.Dot` given a
  rectangle, `font.MeasureString` advance, font metrics, and alignment.
- `HorizontalScroll.TickerX` moves a row from the right edge across the
  viewport. `OverflowX` keeps a fitting row still and scrolls an overflowing
  row with pauses at the ends.
- `DrawRow` draws a rendered row clipped to its viewport. A board that
  already draws into a clipped image can apply the offset to its drawing
  position directly.

For a dynamic board with a prepared row image, pass `ctx.Elapsed` so the
ticker starts on each visit and keeps its position when the scheduler
requests another render at the same time.

```go
scroll := render.HorizontalScroll{StepInterval: 33 * time.Millisecond, PixelsPerStep: 2}
x := scroll.TickerX(ctx.Elapsed, viewport.Dx(), row.Bounds().Dx())
render.DrawRow(dst, viewport, row, x)
```

### Plugin Registration

Plugins call `Register()` from an `init()` function. The core picks them up automatically when the package is blank-imported.

```go
func init() {
    udb_plugin_library.Register(&MyPlugin{})
}
```

## See Also

- [udb-core](https://github.com/benwiebe/udb-core) — the runtime and plugin authoring guide (`docs/PLUGIN_AUTHORING.md`)
- [udb-plugin-samples](https://github.com/benwiebe/udb-plugin-samples) — reference implementations
