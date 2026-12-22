package lib

import "sync"

type Pt struct{ X, Y int }

func (p *Pt) Reset() { *p = Pt{} }

var (
	Count int
	Names []string
	Where Pt
	Tab   = map[string]int{}
	Arr   [3]int
	Hook  = func() string { return "default" }
	Err   error
	Ptr   = &Where
	// Reset shares its name with a method.
	Reset int
	Route Line
	Cells [2]Pt
	Guard sync.Mutex
)

type Line struct{ From, To Pt }

// CountAddress is the address of Count as its own package takes it.
func CountAddress() *int { return &Count }

func ShowAddressed() (int, []string, Pt, [3]int, int, Line, [2]Pt, bool) {
	free := Guard.TryLock()
	if free {
		Guard.Unlock()
	}
	return Count, Names, Where, Arr, Reset, Route, Cells, free
}

func Show() (int, []string, Pt, int, [3]int, string, error, int) {
	return Count, Names, Where, len(Tab), Arr, Hook(), Err, Reset
}
