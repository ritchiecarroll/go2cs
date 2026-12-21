// Package lib sits in the same module as main, a module whose path carries
// the go2cs/ repository marker. main's project reference to it must name the
// project lib actually emits, from whatever directory the converter runs.
package lib

type Counter struct {
	Name  string
	Count int
}

func (c *Counter) Add(n int) {
	c.Count += n
}

func New(name string) *Counter {
	return &Counter{Name: name}
}
