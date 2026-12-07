package types

import (
	"encoding/json"
	"time"
)

// AlertEvent describes one occurrence and the snapshot a board may render for it.
// Type is a stable, namespaced identifier for the payload contract.
type AlertEvent struct {
	Type       string
	OccurredAt time.Time
	ExpiresAt  time.Time
	Duration   time.Duration
	Payload    json.RawMessage
}

// AlertPublisher queues an event for the datasource instance that received this
// function. It reports whether the event was queued and never waits for display
// work. The caller can reuse the payload buffer after the publisher returns.
type AlertPublisher func(AlertEvent) bool

// AlertDatasource is an optional capability of a Datasource. Core reads the
// catalog and registers the publisher after Init and before Start.
type AlertDatasource interface {
	AlertTypes() []string
	SetAlertPublisher(AlertPublisher)
}

// AlertBoardFactory creates a fresh alert board for one config entry.
type AlertBoardFactory = func() AlertBoard

// AlertBoard declares the event type it renders. PrepareAlert runs once per visit
// and can decode and validate the event payload before producing any frames.
type AlertBoard interface {
	AlertType() string
	Init(config json.RawMessage, dimensions BoardDimensions) error
	PrepareAlert(AlertEvent) (AlertRenderer, error)
}

// AlertRenderer draws one frame from the prepared event and visit timing. Return a
// positive frame duration. Core limits the hold to the end of the visit.
type AlertRenderer func(RenderContext) AnimationFrame
