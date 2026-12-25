package lib

type Log struct{ S string }

type Cur struct {
	L   *Log
	N   int
	arr [4]int
}

func (c *Cur) Next(n int) int { c.L.S += "n"; return n }
func (c Cur) Val(n int) int   { c.L.S += "v"; return n }
func (c *Cur) Box() *Cur      { c.L.S += "b"; return c }
func Idx(l *Log, n int) int   { l.S += "x"; return n }
