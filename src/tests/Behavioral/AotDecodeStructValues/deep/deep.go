// Package deep declares a struct that package main never names: it reaches main only as the
// map-value type of lib.Config's exported field, and main does not import this package.
package deep

// Item is a map value of lib.Config.Items. No code anywhere points to it.
type Item struct {
	Code  int
	Label string
}
