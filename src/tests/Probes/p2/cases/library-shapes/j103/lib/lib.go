package lib

import "fmt"

// Sealed is a sealed interface.
type Sealed interface {
	Name() string
	sealed()
}

type Seal struct{ S string }

func (s Seal) Name() string { return s.S }
func (s Seal) sealed()      {}

// Mark has the hidden method alone, with a result.
type Mark interface{ mark() int }

type Marked int

func (m Marked) mark() int { return int(m) }

func Take(v any) string {
	r := ""
	if s, ok := v.(Sealed); ok {
		s.sealed()
		r = "sealed " + s.Name()
	} else {
		r = "open"
	}
	if m, ok := v.(Mark); ok {
		r += fmt.Sprint(" mark ", m.mark())
	}
	switch v.(type) {
	case Mark:
		r += " M"
	case Sealed:
		r += " S"
	}
	return r
}
