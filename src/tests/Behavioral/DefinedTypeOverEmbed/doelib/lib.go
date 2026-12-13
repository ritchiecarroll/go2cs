package doelib

// Inner is embedded by value, Counter by pointer; Outer embeds both. A defined type over Outer in ANOTHER
// package reaches Inner's and Counter's fields and methods through promotion, exactly as Outer does.
type Inner struct{ N int }

func (i *Inner) Set(v int) { i.N = v }

func (i Inner) Get() int { return i.N }

type Counter struct{ Hits int }

func (c *Counter) Bump() { c.Hits++ }

type Outer struct {
	Inner
	*Counter
	Own int
}
