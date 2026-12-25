package lib

import "fmt"

type Gate interface {
	Name() string
	stamped(n int) string
	latch() string
}

type Door struct{ N string }

func (d Door) Name() string        { return d.N }
func (d Door) stamped(n int) string { return fmt.Sprint(d.N, ".stamped.", n) }
func (d Door) latch() string        { return d.N + ".latch" }

type Turn struct{ Count int }

func (t *Turn) Name() string        { return "turn" }
func (t *Turn) stamped(n int) string { t.Count += n; return fmt.Sprint("turn.stamped.", t.Count) }
func (t *Turn) latch() string        { t.Count++; return fmt.Sprint("turn.latch.", t.Count) }

type Holds struct{ Gate }
type Below struct{ Holds }

func Use(g Gate) string { return g.Name() + " " + g.stamped(1) + " " + g.latch() }

func Values(g Gate) (func(int) string, func() string) { return g.stamped, g.latch }

func Is(v any) string {
	if g, ok := v.(Gate); ok {
		return "gate:" + g.latch()
	}
	if l, ok := v.(interface{ latch() string }); ok {
		return "latch:" + l.latch()
	}
	return "none"
}
