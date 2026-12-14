// Package iterlib exports btree's iterator shape so that another package consumes it: a defined type over an
// instantiated generic named func type, and a function taking one.
package iterlib

type ItemIteratorG[T any] func(item T) bool

type ItemIterator ItemIteratorG[int]

// Each calls it on each of vs until it returns false and reports how many it visited.
func Each(vs []int, it ItemIterator) int {
	n := 0

	for _, v := range vs {
		n++

		if !it(v) {
			break
		}
	}

	return n
}
