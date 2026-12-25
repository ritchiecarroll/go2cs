package lib

type I interface{ m() string }

type impl struct{ n int }

func (i impl) m() string { return "lib" }

type inner struct{ I }

type Outer struct{ inner }

type Direct struct{ I }

type Plain struct{ impl }

func New() Outer      { return Outer{inner{impl{1}}} }
func NewD() Direct    { return Direct{impl{2}} }
func NewP() Plain     { return Plain{impl{3}} }
func Call(v any) string {
	if i, ok := v.(I); ok {
		return i.m()
	}
	return "no I"
}
func Take(i I) string { return i.m() }
