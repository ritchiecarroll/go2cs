package ulib

import "P3RU/lib/tlib"

type ByValue struct{ tlib.V }

// Top has Decode from ByValue, two embeds down, beside tlib's struct that has it from an interface.
type Top struct {
	tlib.Inner2
	ByValue
}

// TopV has V's Decode directly.
type TopV struct {
	tlib.Inner2
	tlib.V
}

type Wrapped struct{ Top }

func New(name string) Top {
	return Top{ByValue: ByValue{tlib.V{Name: name}}}
}
