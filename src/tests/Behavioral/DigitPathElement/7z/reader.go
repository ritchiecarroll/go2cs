// Package sevenz is not named for its directory, which cannot be a Go package name.
package sevenz

type Reader struct{ Entries []string }

func (r Reader) Len() int { return len(r.Entries) }

var Opened = 0

func init() { Opened++ }
