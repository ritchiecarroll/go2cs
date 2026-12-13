package donlib

// Inner's field N is promoted through Outer; a defined type named N over Outer in another package reads it as n.N.
type Inner struct{ N int }

type Outer struct {
	Inner
	Own int
}
