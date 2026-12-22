// Package gsclib holds the struct types a consumer package converts to and from.
package gsclib

// Pt is a generic struct.
type Pt[T any] struct{ X, Y T }

// Raw is a struct whose fields are those of Pt[int].
type Raw struct{ X, Y int }
