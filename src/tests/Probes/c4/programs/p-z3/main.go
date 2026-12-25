package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

type A [3]int
type M map[string]any
type P struct {
	X, y int
	N    *P
	F    func()
	C    chan int
	E    error
	I    any
	M    map[int]string
	S    []byte
	A
}
type St struct{ v int }

func (s St) String() string { return "St!" }

type PS struct{ v int }

func (s *PS) String() string { return "PS!" }

type W struct {
	St
	q PS
	p *PS
	i fmt.Stringer
}
type Er struct{}

func (Er) Error() string  { return "er" }
func (Er) String() string { return "str" }

type Fm struct{}

func (Fm) Format(f fmt.State, c rune) {
	w, wo := f.Width()
	p, po := f.Precision()
	fmt.Fprintf(f, "{%c %d%t %d%t %t%t%t%t%t}", c, w, wo, p, po, f.Flag('-'), f.Flag('+'), f.Flag('#'), f.Flag(' '), f.Flag('0'))
}

type Rec map[string]Rec

func main() {
	v := []any{nil, true, 42, -7, uint8(200), uintptr(255), 3.0, -0.5, float32(0.1), 1e100, math.Inf(1), math.NaN(), 2 + 3i, "h\"i\n", 'x', []byte("ab"), [2]byte{1, 2}, []string{"a", "b c"}, []any{1, "x", nil}, map[string]int{"b": 1, "a": 2}, A{1, 2, 3}, M{"k": []int{1}}, struct {
		A int
		b string
	}{1, "z"}, St{1}, &St{2}, PS{3}, &PS{4}, W{St{1}, PS{2}, nil, St{3}}, Er{}, errors.New("e"), Fm{}, time.Duration(1500), []error{errors.New("q"), nil}, [][]int{{1}, nil}, Rec{"a": {"b": nil}}, []St{{1}}, []PS{{1}}, map[St]PS{{1}: {2}}, struct{}{}, [0]int{}, []int(nil), map[string]int(nil), (*PS)(nil), (*int)(nil), error(nil), (func())(nil), (chan int)(nil), strings.Repeat("ab", 2), []rune("hé"), [3]bool{true}}
	for _, f := range []string{"%v", "%+v", "%#v", "%T", "%d", "%s", "%q", "%x", "%X", "%o", "%b", "%t", "%e", "%g", "%8.3f", "%c", "%U", "%5v|", "%-8v|", "%08d", "%+d", "% x", "%#x", "%6.2v|", "%w", "%z", "%#q", "%+q", "%.1s", "%20s|", "%#U", "%#o", "%O", "% d", "%+.2e", "%x|%v"} {
		for i, x := range v {
			if x != nil && strings.Contains(fmt.Sprintf("%T", x), "*main.St") && f != "%v" && f != "%s" {
				continue
			}
			fmt.Println(f, i, fmt.Sprintf(f, x))
		}
	}
	p := P{X: 1, N: nil, E: errors.New("e"), I: St{1}, M: map[int]string{2: "b", 1: "a"}, S: []byte("x"), A: A{1}}
	fmt.Printf("%v\n%+v\n", p, p)
	fmt.Printf("%d %s\n", 1)
	fmt.Printf("%d\n", 1, 2)
	fmt.Printf("%[3]v %[1]v %v %[9]d %[x]d\n", 1, 2, 3)
	fmt.Printf("%*.*f|%-*d|%*d\n", 8, 2, math.Pi, 5, 7, -5, 7)
	fmt.Printf("%!\n%")
	fmt.Println()
	fmt.Printf("%.3x|%.0f|%.f|%5.1q|%+.3g|%#.3g|%.10g|%g\n", "abcdef", 2.5, 3.5, "xyz", 1234.5678, 1.0, 1.0/3, float32(1)/3)
	fmt.Print("a", "b", 1, 2, true, "c", 3.5, nil, '\n', "\n")
	fmt.Print(1, 2, "\n")
	fmt.Println(fmt.Sprint(St{1}, PS{1}, &PS{1}), fmt.Sprint([]any{&PS{1}, St{}}), fmt.Sprintf("%v %s", W{i: &PS{1}}, []fmt.Stringer{St{1}, &PS{2}}))
	for _, f := range []float64{0, 1, -1, 0.1, 1.0 / 3, 100, 1e6, 1e20, 1e21, 123456789, 1e-4, 1e-5, math.MaxFloat64, 5e-324, math.Copysign(0, -1), 2.5, 1e15 + 0.5, 0.000123456} {
		fmt.Println(f, float32(f), strconv.FormatFloat(f, 'e', 3, 64), strconv.FormatFloat(f, 'g', 5, 32), strconv.FormatFloat(f, 'f', -1, 64)[:1], strconv.FormatFloat(f, 'G', -1, 64), strconv.FormatFloat(f, 'x', -1, 64), strconv.FormatFloat(f, 'b', -1, 32), fmt.Sprintf("%6.3g|%010.2f|%+.1f|%v", f, math.Mod(f, 1e6), math.Mod(f, 1e6), []float32{float32(f)}))
	}
	n, err := fmt.Sscanf("10-abc-0x1f 3.5", "%d-%3s-%v %g", new(int), new(string), new(int), new(float64))
	fmt.Println(n, err)
	var a, b int
	var s string
	n, err = fmt.Sscanf("5,x", "%d,%d", &a, &b)
	fmt.Println(n, err, a, b)
	n, err = fmt.Sscan("7 8 word", &a, &b, &s)
	fmt.Println(n, err, a, b, s)
	n, err = fmt.Sscanln("7", &a, &b)
	fmt.Println(n, err)
}
