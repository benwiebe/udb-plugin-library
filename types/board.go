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
type DynamicBoard interface {
	Board
	Render() AnimationFrame
}

// SlotAwareDynamicBoard is an optional capability for dynamic boards that need
// to time a transition within a configured display slot. The scheduler calls
// RenderForSlot instead of Render when a board implements this interface.
// elapsed starts at zero on each visit and is not reset by datasource refreshes;
// duration is the configured slot length, or zero for an unlimited slot. The
// returned frame duration is measured from the start of the RenderForSlot call.
// Implement Render as well for callers that only support DynamicBoard.
type SlotAwareDynamicBoard interface {
	DynamicBoard
	RenderForSlot(elapsed, duration time.Duration) AnimationFrame
}

// Animation is an array of AnimationFrame that can be played on a board
type Animation = []AnimationFrame

// AnimationFrame is a struct that describes a single frame (image) of an animation and the duration
// it should be displayed for.
type AnimationFrame struct {
	Img      image.Image
	Duration time.Duration
}
