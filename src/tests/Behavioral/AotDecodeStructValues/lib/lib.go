// Package lib carries a struct whose exported field's map value lives in package deep, which the
// importer of lib (package main) does not import.
package lib

import "AotDecodeStructValues/deep"

// Config is decoded by package main.
type Config struct {
	Name  string
	Items map[string]deep.Item
}
