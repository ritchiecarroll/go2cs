// Package seq declares a generic interface and generic functions over it, as an iterator library does.
package seq

// Source hands out values one at a time.
type Source[E any] interface {
	Next() (E, bool)
}

// Collect drains a source. A caller names no type argument: Go infers E from the source's method.
func Collect[E any](s Source[E]) []E {
	var all []E
	for v, ok := s.Next(); ok; v, ok = s.Next() {
		all = append(all, v)
	}
	return all
}

// Chain drains each source in turn.
func Chain[E any](sources ...Source[E]) []E {
	var all []E
	for _, s := range sources {
		all = append(all, Collect(s)...)
	}
	return all
}

// Counter is a source of consecutive ints.
type Counter struct{ At, End int }

// Next returns the counter's value and steps it.
func (c *Counter) Next() (int, bool) {
	if c.At >= c.End {
		return 0, false
	}
	c.At++
	return c.At, true
}
