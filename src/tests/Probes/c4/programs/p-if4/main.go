package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"
)

type Logger interface {
	Log(string)
	Level() int
}
type LogErr interface {
	Logger
	error
}
type base struct {
	lvl int
	buf *strings.Builder
}

func (b base) Level() int    { return b.lvl }
func (b *base) Log(s string) { b.buf.WriteString(s + ";"); b.lvl++ }

type mid struct {
	*base
	lvl string
}
type top struct {
	mid
	Logger
	io.Writer
}

func (t top) Log(s string)   { t.mid.Log("top:" + s) }
func (t *top) Error() string { return "topErr" }

type countW struct {
	io.Writer
	n int
}

func (c *countW) Write(p []byte) (int, error) { c.n += len(p); return c.Writer.Write(p) }

type ReadFn func([]byte) (int, error)

func (f ReadFn) Read(b []byte) (int, error) { return f(b) }

type hidden interface{ hide() int }
type H1 struct{}

func (H1) hide() int { return 1 }

type H2 struct{ hidden }

// override
type Animal interface {
	Name() string
	Speak() string
}
type An struct{ self Animal }

func (a An) Name() string     { return "an" }
func (a An) Speak() string    { return a.Name() + "!" }

type Cat struct{ An }

func (Cat) Name() string { return "cat" }

// errors
type NotFound struct{ what string }

func (n NotFound) Error() string        { return n.what + " nf" }
func (n NotFound) Is(t error) bool      { return t == os.ErrNotExist }

type Temp struct {
	error
	d time.Duration
}

func (t *Temp) Unwrap() error { return t.error }
func (t *Temp) As(x any) bool {
	if p, ok := x.(*NotFound); ok {
		p.what = "via As"
		return true
	}
	return false
}

type codeErr int

func (c codeErr) Error() string { return fmt.Sprint("code", int(c)) }

type sentinel struct{ s string }

func (s *sentinel) Error() string { return s.s }

var S1, S2 = &sentinel{"s"}, &sentinel{"s"}
var E3 error = &sentinel{"s"}

func mayFail(n int) error {
	switch n {
	case 0:
		return nil
	case 1:
		return codeErr(1)
	case 2:
		return S1
	case 3:
		return fmt.Errorf("w3: %w", S2)
	case 4:
		return errors.Join(codeErr(4), &Temp{io.EOF, 1})
	case 5:
		var s *sentinel
		return s
	case 6:
		return NotFound{"x"}
	case 7:
		return fmt.Errorf("no wrap %v", io.EOF)
	case 8:
		return fmt.Errorf("%w; %w", nil, io.EOF)
	}
	return &os.PathError{Op: "op", Path: "p", Err: codeErr(9)}
}

type Shape interface {
	Area() float64
	Perimeter() float64
}
type Rect struct{ w, h float64 }
type Circle struct{ r float64 }

func (r Rect) Area() float64        { return r.w * r.h }
func (r Rect) Perimeter() float64   { return 2 * (r.w + r.h) }
func (c *Circle) Area() float64     { return 3 * c.r * c.r }
func (c *Circle) Perimeter() float64 { return 6 * c.r }

type byArea []Shape

func (b byArea) Len() int           { return len(b) }
func (b byArea) Less(i, j int) bool { return b[i].Area() < b[j].Area() }
func (b byArea) Swap(i, j int)      { b[i], b[j] = b[j], b[i] }

type Tm struct{ time.Time }
type StrB struct{ strings.Builder }

type num int

func (n *num) Add(i int) *num { *n += num(i); return n }
func (n num) Val() int        { return int(n) }

type Adder interface{ Add(int) *num }
type Valer interface{ Val() int }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v\n", name, r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

func main() {
	sb := &strings.Builder{}
	t := top{mid: mid{&base{1, sb}, "L"}}
	t.Log("x")
	t.mid.Log("y")
	t.base.Log("z")
	fmt.Println(sb.String(), t.lvl, t.base.lvl, t.mid.Level())
	try("ambig embedded nil", func() any { return t.Logger == nil })
	try("nil writer", func() any { n, _ := t.Write(nil); return n })
	_, isL := any(t.mid).(Logger)
	_, isL2 := any(t).(Logger)
	_, isE := any(&t).(error)
	_, isE2 := any(t).(error)
	_, isW := any(t).(io.Writer)
	fmt.Println(isL, isL2, isE, isE2, isW)
	var bb bytes.Buffer
	cw := &countW{Writer: &bb}
	cw2 := &countW{Writer: cw}
	fmt.Fprintf(cw2, "%s-%d", "ab", 5)
	io.WriteString(cw2, "zz")
	fmt.Println(cw.n, cw2.n, bb.String())
	i := 0
	data, err := io.ReadAll(ReadFn(func(b []byte) (int, error) {
		if i++; i > 3 {
			return 0, io.EOF
		}
		return copy(b, fmt.Sprint(i, ",")), nil
	}))
	fmt.Printf("%s %v\n", data, err)
	fmt.Println(H2{H1{}}.hide(), hidden(H2{H1{}}).hide(), Cat{}.Speak(), Animal(Cat{}).Name(), Cat{}.An.Name())
	for n := range 10 {
		e := mayFail(n)
		var ce codeErr
		var s *sentinel
		var nf NotFound
		var pe *os.PathError
		var tm *Temp
		isNil := e == nil
		var txt string
		if n != 5 && e != nil {
			txt = strings.ReplaceAll(e.Error(), "\n", "/")
		}
		fmt.Println(n, isNil, txt, errors.Is(e, S1), errors.Is(e, S2), errors.Is(e, E3), errors.Is(e, io.EOF), errors.Is(e, os.ErrNotExist), errors.Is(e, codeErr(4)), errors.Is(e, codeErr(9)), errors.As(e, &ce), ce == 1, errors.As(e, &s), s != nil, errors.As(e, &nf), nf.what, errors.As(e, &pe), errors.As(e, &tm))
	}
	fmt.Println(S1 == S2, E3 == error(S1), error(S1) == error(S1), *S1 == *S2, mayFail(1) == mayFail(1), mayFail(1) == codeErr(1), mayFail(6) == NotFound{"x"}, mayFail(6) == error(NotFound{"y"}))
	shapes := []Shape{Rect{3, 4}, &Circle{1}, &Rect{1, 1}, Rect{2, 2}}
	sort.Sort(byArea(shapes))
	for _, s := range shapes {
		switch v := s.(type) {
		case Rect:
			v.w = 100
			fmt.Print("R", v.h, " ")
		case *Rect:
			v.w = 100
			fmt.Print("*R", v.h, " ")
		case *Circle:
			fmt.Print("C", v.r, " ")
		}
	}
	fmt.Println(shapes[0].Area(), shapes[3].Area(), shapes[2] == Shape(Rect{2, 2}), shapes[2] == shapes[2])
	tt := Tm{time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)}
	fmt.Println(tt.Year(), tt, tt.Add(time.Hour).Hour(), fmt.Sprintf("%v|%s|%d", tt, tt, tt.Month()))
	var s2 StrB
	s2.WriteString("hey")
	fmt.Println(s2.String(), s2.Len())
	var n num
	n.Add(1).Add(2)
	var ad Adder = &n
	ad.Add(3)
	f := ad.Add
	f(4)
	var vl Valer = n
	n.Add(100)
	fmt.Println(n.Val(), vl.Val(), ad.(Valer).Val(), n)
	var w io.Writer
	var bp *bytes.Buffer
	w = bp
	fmt.Println(w == nil, bp == nil, w != nil && w.(*bytes.Buffer) == nil)
	try("iface compare to typed", func() any { return w == (*bytes.Buffer)(nil) })
	try("string on nil buf", func() any { return bp.String() })
	var e1, e2 error
	fmt.Println(e1 == e2, e1 == error(nil), errors.Is(e1, e2))
	// interface holding interface pointers
	var an any = 5
	pa := &an
	*pa = "changed"
	fmt.Println(an, *pa == any("changed"))
	arr := []any{1, 2}
	for i := range arr {
		p := &arr[i]
		*p = fmt.Sprint(*p, "!")
	}
	fmt.Println(arr)
	// func compare in interface nil
	type cb struct{ f func(); g fmt.Stringer }
	fmt.Println(cb{}.f == nil, cb{}.g == nil, cb{g: time.Second}.g)
	fmt.Println(strings.Compare(fmt.Sprintf("%v", LogErr(nil)), "<nil>"), LogErr(nil) == nil)
	// map w/ iface vals
	reg := map[string]func(...any) Shape{"r": func(a ...any) Shape { return Rect{a[0].(float64), a[1].(float64)} }}
	fmt.Println(reg["r"](2.0, 3.0).Area())
	try("factory bad", func() any { return reg["r"](2, 3.0) })
	var sh Shape
	try("nil shape", func() any { return sh.Area() })
	try("nil *Circle", func() any { sh = (*Circle)(nil); return sh.Area() })
	try("nil *Rect value method", func() any { sh = (*Rect)(nil); return sh.Area() })
}
