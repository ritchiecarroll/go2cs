// Package lib has interfaces with an unexported method of its own.
package lib

type Hid interface {
	Name() string
	hid()
}

type Open interface{ Name() string }

type T struct{}

func (T) Name() string { return "lib.T" }
func (T) hid()         {}

func NewHid() Hid { return T{} }
