// Package boxlib declares a GENERIC struct for a sibling package to embed.
package boxlib

// Box is a generic struct with an exported field over its type parameter (V) and one
// that does not mention it (N).
type Box[T any] struct {
	V T
	N int
}
