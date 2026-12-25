package lib2
import "strconv"
type A interface{ Dec() string; seal() string }
type B interface{ mark() }
type C interface{ seal() string; mark() }
type E interface{ A; Num(int) (int, error); note(x int, s ...string) string }
type F interface{ note(x int, s ...string) string }
type V1 struct{ N string }
func (v V1) Dec() string { return "V1d"+v.N }
func (v V1) seal() string { return "V1s"+v.N }
type P1 struct{ K int }
func (p *P1) Dec() string { p.K++; return "P1d"+strconv.Itoa(p.K) }
func (p *P1) seal() string { p.K+=10; return "P1s"+strconv.Itoa(p.K) }
func (p *P1) mark() { p.K+=100 }
type M1 struct{}
func (M1) mark() {}
type T1 struct{ Z int }
func (t T1) note(x int, s ...string) string { return "T1n"+strconv.Itoa(x+len(s)+t.Z) }
func (t T1) Num(i int) (int, error) { return i+1, nil }
type Str string
func (s Str) seal() string { return "Str"+string(s) }
type hid struct{ V1 }
type Hold struct{ hid }
type HoldP struct{ P1; M1x }
type M1x struct{ T1 }
type Both struct{ V1; M1 }
type BothP struct{ *V1; T1 }
type Gen[T any] struct{ X T }
func (g Gen[T]) mark() {}
func Show(v any) string {
	r := ""
	if a, ok := v.(A); ok { r += " A:" + a.Dec() + "," + a.seal() }
	if b, ok := v.(B); ok { b.mark(); r += " B" }
	if c, ok := v.(C); ok { c.mark(); r += " C:" + c.seal() }
	if e, ok := v.(E); ok { n, _ := e.Num(3); r += " E:" + e.Dec() + e.note(n, "x", "y") }
	if f, ok := v.(F); ok { r += " F:" + f.note(1) }
	switch x := v.(type) {
	case E: r += " swE"
	case F: r += " swF" + x.note(2)
	case C: r += " swC"
	case A: r += " swA" + x.seal()
	case B: r += " swB"
	}
	return r
}
