// Package impl declares the types and converts nothing, so it publishes no adapter.
package impl

import "fmt"

type T struct{ N int }

func (t *T) Show() string { return fmt.Sprint("T", t.N) }

type V struct{ N int }

func (v V) Show() string { return fmt.Sprint("V", v.N) }
