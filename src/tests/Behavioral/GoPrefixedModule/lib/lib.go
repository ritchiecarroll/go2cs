// Package lib lives under a module path that starts "go.", so its converted namespace sits under go.go.
package lib

// Marshaler constrains the generic types in main.
type Marshaler interface {
	Mark() string
}

// Tag is a Marshaler.
type Tag string

func (t Tag) Mark() string { return "<" + string(t) + ">" }
