package main

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"os"
	"strings"
	"time"
)

type P struct{ X, Y int }
type N struct {
	A  int
	B  string
	C  *P
	D  P
	E  []P
	F  map[string]P
	G  any
	H  error
	I  func()
	J  chan int
	K  [2]bool
	L  []byte
	M  float64
	n  int8
	o  []string
	P_ *int
	Q  [3]byte
	R  uintptr
	S  complex64
	T  []any
	U  struct{ Z rune }
}
type St int

func (s St) String() string { return "St!" + fmt.Sprint(int(s)) }

type PS struct{ v int }

func (p *PS) String() string { return fmt.Sprint("PS", p.v) }

type GS struct{ v int }

func (g GS) GoString() string { return "GS<go>" }

type Fm struct{}

func (Fm) Format(f fmt.State, c rune) {
	w, wok := f.Width()
	p, pok := f.Precision()
	fmt.Fprintf(f, "[%c %d %v %d %v %v%v%v%v%v %s]", c, w, wok, p, pok, f.Flag('+'), f.Flag('-'), f.Flag('#'), f.Flag(' '), f.Flag('0'), fmt.FormatString(f, c))
}

type PanicS struct{}

func (PanicS) String() string { panic("ouch") }

type NilS struct{ x int }

func (n *NilS) String() string { return fmt.Sprint(n.x) }

type Er struct{ c int }

func (e Er) Error() string { return "Er" }

type B []byte
type By byte
type Bys []By
type Ss []string
type Mp map[St]St
type Rec struct {
	V    int
	Next *Rec
}
type Emb struct {
	P
	St
	Name string
}
type Emb2 struct {
	P
	*Rec
}
type Bl bool
type Fl float32
type Strr string
type Iface interface{ Foo() }
type hid struct {
	s St
	e error
	t time.Duration
	i any
}

func main() {
	vals := []any{
		0, -5, 42, int8(-7), uint8(200), 'x', int64(1 << 40), uintptr(10), 3.0, -2.5, 1e21, 1e-7, float32(0.1), math.NaN(), math.Inf(-1), math.Copysign(0, -1),
		"hi\n\"q\"é\x00\xff", "", true, nil, []int{1, 2}, []int(nil), []int{}, [2]string{"a", "b"}, []string{"a b", "c"}, []byte("ab\x01"), [3]byte{1, 2, 3}, []byte(nil),
		map[string]int{"b": 2, "a": 1}, map[string]int(nil), P{1, -2}, &P{1, 2}, (*P)(nil), []P{{1, 2}, {3, 4}}, []*P{nil}, &[]int{1}, &map[int]int{1: 2}, &[2]int{1, 2},
		struct{}{}, struct {
			A any
			b error
		}{nil, nil}, St(3), []St{1, 2}, map[St]St{1: 2}, &PS{4}, PS{4}, GS{1}, []GS{{1}}, &GS{2}, Er{1}, errors.New("e!"), []error{errors.New("x"), nil}, 1 + 2i, complex64(-1i), B("xyz"), By(5), Bys{1, 2}, Ss{"q"}, Mp{1: 2},
		Emb{P{1, 2}, 3, "n"}, Rec{1, nil}, Bl(true), Fl(2.5), Strr("s"), time.Duration(1500) * time.Millisecond, hid{1, Er{2}, 5, St(6)}, [][]int{{1}, nil, {2, 3}}, []any{1, "a", nil, 2.5, []any{P{1, 2}}}, [0]int{}, []bool{true, false}, []float64{1, 2.5}, time.March, time.Monday, big.NewInt(77), *big.NewInt(5), Fm{}, []Fm{{}}, int32(65), []rune("ab"), uint64(math.MaxUint64), PanicS{}, (*NilS)(nil), []any{PanicS{}},
	}
	verbs := []string{"%v", "%+v", "%#v", "%T", "%d", "%s", "%q", "%x", "%X", "%t", "%c", "%U", "%#U", "%o", "%#x", "%b", "%e", "%g", "%6.2f", "%08v", "%-8v|", "%+d", "% x", "%#q", "%+q", "%O", "%#o", "% d", "%08.3f", "%+.2e", "%x", "%5t", "%.2s", "%5.1q", "%-5d|", "%05d", "%+08d", "%.3d", "%8.3d|", "%G", "%#g", "%.3g", "%#.3x", "%z", "%!"}
	for i, v := range vals {
		for _, f := range verbs {
			if f == "%p" {
				continue
			}
			s := fmt.Sprintf(f, v)
			if strings.Contains(s, "0xc0") {
				s = "ADDR"
			}
			fmt.Printf("%d %s %s\n", i, f, s)
		}
	}
	n := N{A: 1, B: "b", C: nil, D: P{1, 2}, E: []P{{3, 4}}, F: map[string]P{"k": {5, 6}}, G: P{7, 8}, H: Er{1}, K: [2]bool{true, false}, L: []byte("hi"), M: 1.5, n: 3, o: []string{"x"}, Q: [3]byte{1, 2, 3}, R: 16, S: 1i, T: []any{1, "z", nil}}
	fmt.Printf("%v\n%+v\n%#v\n%T\n", n, n, n, n)
	fmt.Printf("%v\n%+v\n%#v\n", &n, &n, N{})
	fmt.Printf("%s\n%d\n%x\n%q\n", n, n, n, n)
	// arg errors
	fmt.Printf("%d %d\n", 1)
	fmt.Printf("%d\n", 1, 2)
	fmt.Printf("%[2]d %[1]d %d\n", 1, 2)
	fmt.Printf("%[3]d %[x]d %[1]*d %[2]*[1]d|\n", 1, 5)
	fmt.Printf("%*d|%-*d|%.*f|%*d\n", 5, 1, 5, 2, 2, 3.14159, -6, 7)
	fmt.Printf("%!|%%|%5%|%\n")
	fmt.Printf("%v %v\n", fmt.Sprint("a", 1, 2, "b", "c", 3.0, nil, nil), fmt.Sprintln("a", 1, true))
	fmt.Printf("%.3v|%10.3v|%-10v|%010.2f|%+.1f|% .2f|%x|%X|%#v|%#v\n", 3.14159, "abcdef", "ab", -3.14159, 2.0, 1.0, 1.5, -1.5, 1.0, 1e6)
	fmt.Printf("%6d|%-6d|%06d|%x|%X|%#X|%#b|%+d|%q|%#q|%c|%U\n", 42, 42, -42, -255, 255, 255, 5, 5, 'x', '☺', 0x1F600, 0x1F600)
	fmt.Printf("%s|%10s|%-10s|%.2s|%q|%x|% x|%#x|%# x|%X\n", "héllo", "héllo", "héllo", "héllo", "héllo", "héllo", "hé", "hé", "hé", "hé")
	fmt.Printf("%t|%v|%08b|%o|%#o|%O\n", false, true, 5, 8, 8, 8)
	fmt.Printf("%v %s %d\n", []any{1, "a", nil}, []any{1, "a", nil}, []any{1, "a", nil})
	fmt.Printf("%p %v %t\n", nil, (func())(nil), (*int)(nil) == nil)
	fmt.Printf("%v %+v %#v %#v %#v\n", Emb2{}, Emb2{P{1, 2}, nil}, Emb2{}, struct{ A []int }{}, map[P]*int{{1, 2}: nil})
	fmt.Printf("%#v %#v %#v %#v %#v %#v %#v\n", St(1), []St{1}, uint8(1), []uint8{1}, 'x', "a`b", []any{1, 2.0, "s", nil, int8(1), true, P{}})
	fmt.Printf("%#v %#v %#v %#v\n", Strr("x"), Bl(true), Fl(1), Mp{1: 2})
	fmt.Printf("%w %v\n", errors.New("x"), fmt.Errorf("%w", nil))
	fmt.Printf("%v %d %s\n", &[]P{{1, 2}}, &[]int{1}, &[]string{"a"})
	fmt.Printf("%v\n", []any{&P{1, 2} == nil, map[string]any{"z": []int{1}, "a": map[int]string{2: "b", 1: "a"}}})
	fmt.Printf("%6v|%-6v|%06v|%6v\n", []int{1, 22}, []string{"a", "b"}, []int{3, -4}, map[string]int{"a": 1})
	fmt.Printf("%6.2v|%.1f|%5t|%v\n", []float64{1.234, 5.678}, []float32{1.25, 2.35}, []bool{true}, [2][2]int{{1, 2}, {3, 4}})
	fmt.Println(fmt.Sprintf("%s", error(nil)), fmt.Sprintf("%v", error(nil)), fmt.Sprintf("%d", "x"), fmt.Sprintf("%s", 5), fmt.Sprintf("%s", []string{"a"}), fmt.Sprintf("%.2f", "s"))
	println2 := fmt.Sprintln()
	fmt.Printf("%q\n", println2)
	fmt.Print(1, 2, "a", "b", 3, 'c', 4.5, true, false, nil, "\n")
	fmt.Print("a", "b", 1, 1, "c\n")
	fmt.Fprintln(os.Stdout, P{}, &P{}, []string{}, [][]string{{}}, map[string][]int{"a": nil})
	var a, b int
	var s string
	var f float64
	c, err := fmt.Sscanf("10-20 abc 1.5", "%d-%d %s %f", &a, &b, &s, &f)
	fmt.Println(c, err, a, b, s, f)
	c, err = fmt.Sscan("7 0x1f q", &a, &b, &a)
	fmt.Println(c, err, a, b)
	c, err = fmt.Sscanln("1 2\n3", &a, &b)
	fmt.Println(c, err, a, b)
	var x uint8
	c, err = fmt.Sscan("300", &x)
	fmt.Println(c, err, x)
	var r1 rune
	var by []byte
	var bo bool
	c, err = fmt.Sscanf("z ff true", "%c %x %t", &r1, &by, &bo)
	fmt.Println(c, err, r1, by, bo)
	println("to stderr", 1, true, 1.5, 'x', int8(-3), uint64(1<<63), "é", 1+2i)
	print("a", 1, "b\n")
}
