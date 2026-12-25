// Package lib holds variables the program assigns through a dot import.
package lib

type Pt struct{ X, Y int }

type Set[T comparable] map[T]bool

var (
	Count  int
	Event  string
	Lock   = "lock"
	Object any
	Params []int
	Base   *Pt
	Where  Pt
	Seen   = Set[string]{}
	Fn     func(int) int
	Ch     = make(chan int, 2)
	Grid   [2][2]int
	Total  float64
	Flag   bool
	count  int
)

func Show() string {
	base := "<nil>"
	if Base != nil {
		base = "&" + sprint(*Base)
	}
	fn := 0
	if Fn != nil {
		fn = Fn(1)
	}
	return sprintAll(Count, Event, Lock, Object, Params, base, Where, len(Seen), fn, len(Ch), Grid, Total, Flag, count)
}

func Bump() { count++ }
