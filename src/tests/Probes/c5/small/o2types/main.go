package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"sort"
	"strings"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}
type Named interface{ Name() string }
type NamedShape interface {
	Shape
	Named
}
type base string

func (b base) Name() string { return string(b) }

type Circle struct {
	base
	R float64
}
type Rect struct {
	*base
	W, H float64
}

func (c Circle) Area() float64      { return math.Pi * c.R * c.R }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.R }
func (r *Rect) Area() float64       { return r.W * r.H }
func (r *Rect) Perimeter() float64  { return 2 * (r.W + r.H) }

type byArea []Shape

func (b byArea) Len() int           { return len(b) }
func (b byArea) Less(i, j int) bool { return b[i].Area() < b[j].Area() }
func (b byArea) Swap(i, j int)      { b[i], b[j] = b[j], b[i] }

type Perm uint

const (
	Read Perm = 1 << iota
	Write
	_
	Exec
	All = Read | Write | Exec
)

func (p Perm) String() string {
	var s []string
	for _, x := range []struct {
		p Perm
		n string
	}{{Read, "r"}, {Write, "w"}, {Exec, "x"}} {
		if p&x.p != 0 {
			s = append(s, x.n)
		}
	}
	return "{" + strings.Join(s, "|") + "}"
}

type Tree struct {
	Left, Right *Tree
	Val         int
}

func (t *Tree) Insert(v int) *Tree {
	if t == nil {
		return &Tree{Val: v}
	}
	child := &t.Left
	if v > t.Val {
		child = &t.Right
	}
	*child = (*child).Insert(v)
	return t
}

func (t *Tree) Walk(f func(int)) {
	if t != nil {
		t.Left.Walk(f)
		f(t.Val)
		t.Right.Walk(f)
	}
}

type Temp float64
type Celsius struct{ Temp }

func (t *Temp) Add(d float64) *Temp { *t += Temp(d); return t }

func describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int, int64:
		return fmt.Sprintf("int %v", x)
	case []int:
		return fmt.Sprintf("ints %d", len(x))
	case func() int:
		return fmt.Sprint("func ", x())
	case NamedShape:
		return "shape " + x.Name()
	case error:
		return "error " + x.Error()
	case fmt.Stringer:
		return "stringer " + x.String()
	case map[string]any:
		return fmt.Sprint("map ", x)
	case *int:
		return fmt.Sprint("ptr ", *x)
	default:
		return fmt.Sprintf("other %T", x)
	}
}

func main() {
	bn := base("box")
	shapes := []Shape{Circle{"unit", 1}, &Rect{&bn, 1, 2}, &Circle{"small", .5}}
	sort.Sort(sort.Reverse(byArea(shapes)))
	for _, s := range shapes {
		n := s.(Named)
		fmt.Printf("%-6s %7.3f %T\n", n.Name(), s.Area(), s)
	}
	bn = "renamed"
	fmt.Println(shapes[1].(NamedShape).Name(), All, Read|Exec, Perm(0), uint(Exec))
	var t *Tree
	for _, v := range []int{5, 2, 8, 1, 9, 3} {
		t = t.Insert(v)
	}
	sum := 0
	t.Walk(func(v int) { sum = sum*10 + v })
	j, _ := json.Marshal(t.Left)
	fmt.Println(sum, string(j))
	c := Celsius{20}
	c.Add(1.5).Add(2)
	add := c.Add
	add(10)
	fmt.Printf("%v %+v %#v\n", c, c, c)
	k := 3
	for _, v := range []any{nil, 1, int64(2), int8(3), []int{1}, func() int { return 4 }, shapes[0], fs.ErrNotExist, Exec, map[string]any{"b": 1, "a": nil}, &k, struct{}{}, [2]bool{}, errors.New, 'x', 2i} {
		fmt.Println(describe(v))
	}
	var i8 int8 = math.MaxInt8
	i8++
	var u uint8 = 3
	u -= 5
	x := -7
	fmt.Println(i8, u, x/2, x%3, x>>1, uint32(x), ^x, x&^3, 1<<u>>60)
	fmt.Printf("%08.3f|%+d|%x|%X|%o|%b|%e|%g|%q|%U|%c|%5t|%-5s|%5.1s|%p\n", math.E, 5, "hi", 255, 8, 5, 123456.789, 1e-7, "a\tb", '⌘', 0x1F600, true, "ab", "xyz", nil)
	fmt.Printf("%v %d %s %!|%z %d\n", []string{"a"}, []int{1}, 5, 3)
	fmt.Printf("%#v %#v %#v %#v\n", &Tree{Val: 8}, []any{1, "a", nil}, map[string]bool{"k": true}, struct {
		A int
		B *int
	}{})
	fmt.Printf("%6.2f%% %*d %-*d| %[2]d %[1]v\n", 12.345, 5, 42, 5, 7)
}
