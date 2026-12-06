// Package ptrembedns lives at "go/ptrembedns", so its C# namespace is go.go:
// neither the importer's namespace, nor the root "go", nor an enclosing segment
// of it. An interface adapter in the importer cannot see this package's
// extension methods through `using go;` alone.
package ptrembedns

// Counter has pointer-receiver methods (ж<Counter> extensions in C#) and
// value-receiver methods (ref/in/value Counter extensions in C#).
type Counter struct {
	hits []int
	name string
}

func NewCounter(name string) *Counter {
	return &Counter{hits: make([]int, 1), name: name}
}

func (c *Counter) Bump(n int) { c.hits[0] += n }

func (c *Counter) Rename(s string) { c.name = s }

func (c Counter) Total() int { return c.hits[0] }

// Stamp has a VALUE receiver but writes through the shared slice, so the
// write lands in the embedded Counter's backing array.
func (c Counter) Stamp(n int) { c.hits[0] = c.hits[0]*10 + n }

func (c Counter) Name() string { return c.name }

// Gauge is a second pointer-embeddable type, for the multi-embed shape.
type Gauge struct {
	levels []int
}

func NewGauge() *Gauge { return &Gauge{levels: make([]int, 1)} }

func (g *Gauge) Raise(n int) { g.levels[0] += n }

func (g Gauge) Level() int { return g.levels[0] }

// Mark has a value receiver and writes through the shared slice.
func (g Gauge) Mark(n int) { g.levels[0] = g.levels[0]*100 + n }
