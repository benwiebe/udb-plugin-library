package types

import "time"

// SchedulingField describes a stable name in a datasource's scheduling catalog.
// An empty EnumValues list declares a boolean. Otherwise it lists the allowed
// string values for an enum.
type SchedulingField struct {
	Description string
	EnumValues  []string
}

// SchedulingFact holds a bool or an enum string and its exclusive validity
// deadline. Use the underlying observation's deadline, even when read later.
type SchedulingFact struct {
	Value      any
	ValidUntil time.Time
}

// SchedulingDatasource is an optional capability of a Datasource. It exposes
// facts for user-defined scheduling rules without granting display control.
type SchedulingDatasource interface {
	// SchedulingFields declares the fields this instance can report. A field
	// can be temporarily absent from SchedulingFacts.
	SchedulingFields() map[string]SchedulingField
	// SchedulingFacts reads one consistent snapshot of the latest cached
	// facts. Omit unknown values. This method must be concurrency-safe and
	// return promptly without fetching data. Returned maps must remain safe
	// to read after the method returns.
	SchedulingFacts() map[string]SchedulingFact
}
