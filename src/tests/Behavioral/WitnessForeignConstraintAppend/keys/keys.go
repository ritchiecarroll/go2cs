// Package keys holds a constraint interface for another package's generic function: Key meets it by value and
// *Link by pointer.
package keys

type Key struct{ Name string }

// Of makes Key satisfy Keyed by value.
func (k Key) Of() Key { return k }

type Keyed interface{ Of() Key }

type Link struct{ Target string }

func (l *Link) Of() Key { return Key{Name: l.Target} }
