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

## Fonts

The library also includes a `fonts` package for LED matrix and other low-resolution text rendering.

- `FitPixelFace(text, maxWidth, maxHeight, PixelFontAuto)` returns a hard-edged bitmap face scaled to fit the target rectangle.
- `PixelFontAuto` selects 3×7 scoreboard-style numerals for numeric text such as clocks and scores, and a 5×7 dot-matrix face for general labels. If the preferred face exceeds either bound at scale 1, it falls back to the 3×5 `PixelFontCondensed` face.
- `PixelFontStyleForTextBounds(text, maxWidth, maxHeight)` exposes that choice for custom layouts. `PixelFontStyleForText(text)` selects only by text, without considering bounds.
- `PixelFace(PixelFaceOptions{Style: PixelFontCondensed, Scale: 2, LetterSpacing: -1})` creates an explicitly styled face. Scale is an integer multiplier (minimum 1); negative letter spacing uses the font default, zero removes the gap, and positive values add that many unscaled pixels after every glyph, including the last. `PixelFace` treats `PixelFontAuto` as dot-matrix because it has no text or bounds to inspect.
- `PixelFontSilkscreenBold` and `PixelFontPixelifySansBold` are full-text faces available through both `PixelFace` and `FitPixelFace`. They render mixed-case text, digits and punctuation as hard-edged pixels; they are opt-in and do not change automatic font selection.
- `FitPixelFace` uses default spacing and the largest integer scale that fits. Explicit styles never fall back. When no face fits at scale 1, it still returns a scale-1 face: measure the result before deciding to wrap, clip, or shorten the text.
- Colons and spaces have matching advances in all bitmap styles, so replacing `:` with a space for blinking keeps the text width and subsequent glyph positions stable.
- Text faces map ASCII lowercase letters to uppercase. Unsupported characters render as `?`.
- The bitmap faces implement `golang.org/x/image/font.Face`, so plugin authors can use `font.MeasureString` and `font.Drawer` normally.
- The older TrueType helpers remain available for boards that explicitly want outline fonts, but they are no longer the preferred path for pixel-board UI text.
- Third-party font license texts are included under `fonts/assets/*/OFL.txt`.

For example, a board can use an automatically fitted bold face with:

```go
face := fonts.GetUdbFonts().FitPixelFace("Nn8:04", width, height, fonts.PixelFontSilkscreenBold)
```

The original bitmap APIs above are available starting in **v0.7.0**. The bold full-text faces are available starting in **v0.8.0**. Plugins can select the current version with:

```sh
go get github.com/benwiebe/udb-plugin-library@v0.10.0
```

Only the font files currently used by the package are bundled, to keep module size down.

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
