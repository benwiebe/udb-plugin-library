package types

import (
	"encoding/json"
	"image"
	"time"
)

// BoardType is a string to describe the type of a board to ensure that the correct type
// cast is used when creating a board. The supported types are: static, animated and dynamic
type BoardType string

const (
	BoardTypeStatic   BoardType = "static"
	BoardTypeAnimated BoardType = "animated"
	BoardTypeDynamic  BoardType = "dynamic"
)

// BoardDimensions is a struct to describe the dimensions of a board
type BoardDimensions struct {
	Width  int
	Height int
}

// BoardFactory is a constructor that returns a fresh Board instance.
// Plugins return these from GetBoardMap() so the core can create one instance per
// board config entry — enabling multiple configs to reference the same board type
// with different settings.
type BoardFactory = func() Board

// Board is an interface for all boards' common methods. Board and its related interfaces
// are used to describe the different types of boards that are provided by a plugin and
// which can be displayed on the screen.
type Board interface {
	GetId() string
	GetName() string
	GetSupportedDimensions() []BoardDimensions
	GetType() BoardType
	// GetDatasourceType returns the type identifier of the datasource this board requires.
	// Type identifiers follow the convention "author/plugin-name/type-name",
	// e.g. "benwiebe/nhl-plugin/game-data".
	GetDatasourceType() string
	// Init is called once at startup. config is the board's JSON config block, datasource is the
	// wired datasource (may be nil), and dimensions are the display dimensions for the run.
	// Boards should use dimensions to pre-compute layout and cache any derived values here.
	Init(config json.RawMessage, datasource Datasource, dimensions BoardDimensions) error
}

// StaticBoard is an interface for a board which displays a static image
type StaticBoard interface {
	Board
	Render() image.Image
}

// AnimatedBoard is an interface for a board which displays a pre-rendered animated image.
// If a board needs to update while it's being shown, then it should implement DynamicBoard instead.
type AnimatedBoard interface {
	Board
	Render() Animation
}

// DynamicBoard is an interface for a board which displays content that may change while the board
// is being shown. If the board does not need to update while it's being shown, then it should implement
// AnimatedBoard instead.
//
// Render is called repeatedly while the board is on screen. The returned frame's Duration is measured
// from ctx.Now, so time spent rendering does not delay the next frame. The board is re-rendered sooner
// if its datasource signals a change or the slot ends.
type DynamicBoard interface {
	Board
	Render(ctx RenderContext) AnimationFrame
}

// RenderContext describes the moment a DynamicBoard frame is being rendered for.
// New fields may be added over time; boards should ignore fields they do not need.
type RenderContext struct {
	// Now is the time the frame is rendered for. Boards should use it instead of
	// calling time.Now so that a single frame is internally consistent and testable.
	Now time.Time
	// Elapsed is the time since the board's current visit began. It starts at zero
	// each time the board comes on screen and is not reset by datasource changes.
	Elapsed time.Duration
	// SlotDuration is the configured length of the board's visit, or zero if the
	// board is shown indefinitely.
	SlotDuration time.Duration
}

// Animation is an array of AnimationFrame that can be played on a board
type Animation = []AnimationFrame

// AnimationFrame is a struct that describes a single frame (image) of an animation and the duration
// it should be displayed for.
type AnimationFrame struct {
	Img      image.Image
	Duration time.Duration
}
