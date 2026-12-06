// Package lib holds the named maps another package defines its own types over.
package lib

// Header is a named map with a composite value, net/http's Header shape.
type Header map[string][]string

// Add appends v to the values of k.
func (h Header) Add(k, v string) { h[k] = append(h[k], v) }

// Get returns the first value of k, or "".
func (h Header) Get(k string) string {
	if v := h[k]; len(v) > 0 {
		return v[0]
	}
	return ""
}

// Entry is a struct value.
type Entry struct{ N int }

// Table is a named map whose value is this package's struct.
type Table map[int]Entry
