package lib

import "fmt"

type Gate interface {
	Name() string
	sealed(n int) string
	lock() string
}

type Door struct{ N string }

func (d Door) Name() string        { return d.N }
func (d Door) sealed(n int) string { return fmt.Sprint(d.N, ".sealed.", n) }
func (d Door) lock() string        { return d.N + ".lock" }

type Turn struct{ Count int }

func (t *Turn) Name() string        { return "turn" }
func (t *Turn) sealed(n int) string { t.Count += n; return fmt.Sprint("turn.sealed.", t.Count) }
func (t *Turn) lock() string        { t.Count++; return fmt.Sprint("turn.lock.", t.Count) }

type Holds struct{ Gate }
type Below struct{ Holds }

func Use(g Gate) string { return g.Name() + " " + g.sealed(1) + " " + g.lock() }

func Values(g Gate) (func(int) string, func() string) { return g.sealed, g.lock }

func Is(v any) string {
	if g, ok := v.(Gate); ok {
		return "gate:" + g.lock()
	}
	if l, ok := v.(interface{ lock() string }); ok {
		return "lock:" + l.lock()
	}
	return "none"
}
