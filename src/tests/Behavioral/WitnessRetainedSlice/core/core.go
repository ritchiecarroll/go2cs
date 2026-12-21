// Package core declares the constraint, as zap's zapcore declares ObjectMarshaler for zap's Objects.
package core

// Marker is what a retained slice's elements are rendered through.
type Marker interface {
	Mark() string
}
