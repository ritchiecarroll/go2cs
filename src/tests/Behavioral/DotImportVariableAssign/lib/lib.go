package lib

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
	// Reset shares its name with a method, so the converted variable has another one.
	Reset int
)

func Show() (int, []string, Pt, int, [3]int, string, error, int) {
	return Count, Names, Where, len(Tab), Arr, Hook(), Err, Reset
}
