# Changelog

## v0.13.0

- Support numeric scheduling facts with optional unit metadata.

## v0.12.0

- Add the optional `SchedulingDatasource` interface for data-driven board
  overrides. It exposes a field catalog and cached facts with expiry.

## v0.11.0

- Embed each outline font separately so the linker can drop unused font data.
  Use `fonts.BitmapFace` and `fonts.FitBitmapFace` for built-in bitmap glyphs.
- Add opt-in Noto Sans Symbols, Noto Sans Symbols 2, and monochrome Noto Emoji
  packages for rendering Unicode symbols and emoji.

## v0.10.0

- Add the `render` package for low-resolution boards. `HorizontalScroll` uses
  elapsed time for full-width tickers and overflowing rows with end pauses.
- Add `DrawRow` for clipped compositing and `LineOrigin` for single-line
  alignment using Go's image and font types.

## v0.9.0

- **Breaking:** `DynamicBoard.Render` now takes a `RenderContext` carrying the
  frame time (`Now`), time since the visit began (`Elapsed`), and the configured
  slot length (`SlotDuration`). Migrate by changing `Render()` to
  `Render(ctx types.RenderContext)` and using `ctx.Now` in place of `time.Now()`.
- A dynamic frame's `Duration` is now measured from `ctx.Now` rather than from
  when the frame finished displaying.
- Remove the unreleased `SlotAwareDynamicBoard` interface; use `RenderContext`.

## v0.8.0

- Add bold full-text pixel faces `PixelFontSilkscreenBold` and
  `PixelFontPixelifySansBold`, available through `PixelFace` and `FitPixelFace`.
  They are opt-in and do not change automatic font selection.

## v0.7.0

- Release the bitmap font APIs: `UdbFonts.PixelFace`, `UdbFonts.FitPixelFace`,
  `PixelFaceOptions`, `PixelFontAuto`, `PixelFontDotMatrix`, `PixelFontScoreboard`,
  `PixelFontCondensed`, `PixelFontStyleForText`, and `PixelFontStyleForTextBounds`.
  The base bitmap implementation was committed in `866d0e9` after v0.6.0.
- Add a 3×5 condensed font. Automatic selection falls back when the preferred
  numeric or text face exceeds either bound at scale 1.
- Match colon and space advances in all bitmap styles for stable blinking.
- Document scaling, spacing, character coverage, and behavior when text cannot
  fit at scale 1.

Validation: library tests, race tests, and `go vet` passed. Race tests used Go
1.26.1 because the installed Go 1.27.1 failed to build `runtime/race`.
