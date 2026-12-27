// Package lib carries a struct whose exported field's map value lives in package deep, which the
// importer of lib (package main) does not import.
package lib

import "AotDecodeStructValues/deep"

// Config is decoded by package main.
type Config struct {
	Name  string
	Items map[string]deep.Item
}

// Author is embedded below.
type Author struct {
	By string
}

// Stamped has a type defined over it in package main.
type Stamped struct {
	Author
	Title string
}
