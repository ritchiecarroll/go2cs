package geo

import "fmt"

type Point struct{ X, Y int }
type Poly struct {
	Pts  [3]Point
	Name string
	priv [2]int
	Meta struct{ Tags [2]string }
}
type Shape struct {
	Poly
	*Style
	ID [4]byte
}
type Style struct {
	Color [3]uint8
	W     int
}
type ID [4]byte

var Origin = Poly{Name: "origin"}
var Table = [2][2]int{{1, 2}, {3, 4}}
var ByID = map[ID][2]int{}

func (p Poly) Moved(d int) Poly {
	for i := range p.Pts {
		p.Pts[i].X += d
	}
	p.priv[0]++
	return p
}
func (p *Poly) SetPriv(i int)     { p.priv[1] = i }
func (p Poly) Priv() [2]int       { return p.priv }
func (p *Poly) PtsRef() *[3]Point { return &p.Pts }
func (i ID) String() string       { return fmt.Sprintf("%x", [4]byte(i)) }
func (i *ID) Inc()                { i[3]++ }
func New(name string) *Shape      { return &Shape{Poly: Poly{Name: name}, Style: &Style{W: 1}} }
func Get() [2][2]int              { return Table }
func GetRef() *[2][2]int          { return &Table }
func Anon() struct{ A, B int }    { return struct{ A, B int }{1, 2} }
func Call(f func([3]Point)) {
	a := [3]Point{{1, 1}}
	f(a)
	fmt.Println("  call", a)
}

type Sink interface{ Take([2]int) [2]int }

func Drive(s Sink) ([2]int, [2]int) {
	a := [2]int{1, 2}
	return s.Take(a), a
}
