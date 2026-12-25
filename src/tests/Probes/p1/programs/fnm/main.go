package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"reflect"
	"sort"
	"strings"
	"sync"

	"example.com/fnm/lib"
)

type Namer interface{ Name() string }
type Sizer interface{ Size() int }
type Both interface {
	Namer
	Sizer
}

type Base struct{ N string }

func (b Base) Name() string { return "base " + b.N }
func (b Base) Size() int    { return len(b.N) }

type PBase struct{ N string }

func (b *PBase) Name() string { return "pbase " + b.N }
func (b *PBase) Size() int    { b.N += "!"; return len(b.N) }

type Other struct{ N string }

func (o Other) Name() string { return "other " + o.N }
func (o Other) Size() int    { return -1 }

// ordinary field named as its interface type, beside an embedded type with the method
type A1 struct {
	Base
	Namer Namer
}
type A2 struct {
	Namer Namer
	Base
}
type A3 struct {
	*Base
	Namer Namer
}
type A4 struct {
	PBase
	Namer Namer
}
type A5 struct {
	*PBase
	Namer Namer
}
type A6 struct {
	Base
	Both Both
}
type A7 struct {
	Base
	Namer Namer
	Sizer Sizer
	Both  Both
}

// own method beside it
type B1 struct{ Namer Namer }

func (b B1) Name() string { return "b1" }

type B2 struct{ Namer Namer }

func (b *B2) Name() string { return "b2" }

// ordinary field alone: no method at all
type C1 struct{ Namer Namer }
type C2 struct{ Base Base }
type C3 struct{ Base *Base }
type C4 struct {
	Base  Base
	Other Other
}

// field named as its struct type, beside an embedded type
type D1 struct {
	Other
	Base Base
}
type D2 struct {
	Base Base
	Other
}
type D3 struct {
	*Other
	Base *Base
}
type D4 struct {
	Namer
	Base Base
}
type D5 struct {
	Namer
	Both Both
}
type D6 struct {
	Sizer
	Namer Namer
	Base
}

// deeper
type E1 struct{ A1 }
type E2 struct {
	A1
	Namer Namer
}
type E3 struct{ *A1 }
type E4 struct {
	E1
	Base  Base
	Namer Namer
}
type E5 struct {
	C1
	Base
}

// other package and std names
type F1 struct {
	lib.Dog
	Speaker lib.Speaker
}
type F2 struct {
	*lib.Cat
	Speaker lib.Speaker
}
type F3 struct {
	*bytes.Buffer
	Writer io.Writer
	Reader io.Reader
}
type F4 struct {
	Base
	Stringer fmt.Stringer
	error    error
}

func (f F4) String() string { return "f4" }

type MyErr struct{ m string }

func (e MyErr) Error() string { return "myerr " + e.m }

type F5 struct {
	MyErr
	error error
}
type F6 struct {
	sort.IntSlice
	Interface sort.Interface
}
type F7 struct {
	sync.Mutex
	Locker sync.Locker
}

// generics
type G1[T any] struct {
	lib.Box[T]
	Pair lib.Pair[T]
}
type G2[T Namer] struct {
	Base
	Namer T
}
type G3 struct {
	lib.Box[int]
	Pair lib.Pair[int]
}

// alias and unexported
type namer = Namer
type H1 struct {
	Base
	namer namer
}
type quiet interface{ hush() string }
type q0 struct{}

func (q0) hush() string { return "q0" }

type q9 struct{}

func (q9) hush() string { return "q9" }

type H2 struct {
	q0
	quiet quiet
}

func viaParam(n Namer) string    { return n.Name() }
func viaGen[T Namer](n T) string { return n.Name() }
func viaRet(a A1) Namer          { return a }
func has[T any](v any) bool      { _, ok := v.(T); return ok }
func call(k string, n Namer) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(k, "panic", r)
		}
	}()
	call0(k, n)
}

func call0(k string, n Namer) { fmt.Println(k, n.Name(), viaParam(n), reflect.TypeOf(n)) }

func main() {
	o := Other{"o"}
	b := Base{"b"}
	call("A1", A1{b, o})
	call("A1p", &A1{b, o})
	call("A2", A2{o, b})
	call("A2p", &A2{o, b})
	call("A3", A3{&b, o})
	call("A3p", &A3{&b, o})
	call("A4p", &A4{PBase{"p"}, o})
	call("A5", A5{&PBase{"p"}, o})
	call("A5p", &A5{&PBase{"p"}, o})
	call("A6", A6{b, o})
	call("A7", A7{b, o, o, o})
	call("A1nil", A1{Base: b})
	call("A2nil", &A2{Base: b})
	var bo Both = A6{b, o}
	fmt.Println("both", bo.Name(), bo.Size())
	bo = A7{b, o, o, o}
	fmt.Println("both", bo.Name(), bo.Size())
	bo = &A7{b, o, o, o}
	fmt.Println("both", bo.Name(), bo.Size())
	bo = &A4{PBase{"p"}, o}
	fmt.Println("both", bo.Name(), bo.Size(), bo.Size(), bo.Name())
	bo = A5{&PBase{"p"}, o}
	fmt.Println("both", bo.Name(), bo.Size(), bo.Size(), bo.Name())
	call("B1", B1{o})
	call("B1p", &B1{o})
	call("B2p", &B2{o})
	fmt.Println("C", has[Namer](C1{o}), has[Namer](&C1{o}), has[Namer](C2{b}), has[Namer](&C2{b}), has[Namer](C3{&b}), has[Namer](C4{b, o}))
	fmt.Println("B2 value", has[Namer](B2{o}), has[Namer](A4{PBase{"p"}, o}))
	call("D1", D1{o, b})
	call("D1p", &D1{o, b})
	call("D2", D2{b, o})
	call("D3", D3{&o, &b})
	call("D4", D4{o, b})
	call("D4p", &D4{o, b})
	call("D5", D5{o, A6{b, b}})
	call("D6", D6{Namer: o, Base: b})
	call("E1", E1{A1{b, o}})
	call("E1p", &E1{A1{b, o}})
	call("E2", E2{A1{b, o}, o})
	call("E3", E3{&A1{b, o}})
	call("E4", E4{E1{A1{b, o}}, Base{"x"}, o})
	call("E5", E5{C1{o}, b})

	var sp lib.Speaker = F1{lib.Dog{"d"}, &lib.Cat{"c"}}
	fmt.Println("F1", sp.Speak())
	sp = &F1{lib.Dog{"d"}, &lib.Cat{"c"}}
	fmt.Println("F1p", sp.Speak())
	sp = F2{&lib.Cat{"c"}, lib.Dog{"d"}}
	fmt.Println("F2", sp.Speak())
	var rd io.Reader = F3{bytes.NewBufferString("outer"), io.Discard, strings.NewReader("field")}
	all, err := io.ReadAll(rd)
	fmt.Println("F3", string(all), err, has[io.WriterTo](rd), has[io.Writer](rd))
	rd = &F3{bytes.NewBufferString("outer"), io.Discard, strings.NewReader("field")}
	all, err = io.ReadAll(rd)
	fmt.Println("F3p", string(all), err)
	f4 := F4{b, reflect.ValueOf(1), errors.New("e")}
	fmt.Println("F4", f4, &f4, has[error](f4), viaParam(f4))
	var e error = F5{MyErr{"m"}, errors.New("field")}
	fmt.Println("F5", e, e.Error())
	e = &F5{MyErr{"m"}, errors.New("field")}
	fmt.Println("F5p", e)
	f6 := F6{sort.IntSlice{3, 1, 2}, sort.IntSlice{9, 8}}
	sort.Sort(f6)
	fmt.Println("F6", f6.IntSlice, f6.Interface)
	f7 := &F7{Locker: &sync.Mutex{}}
	var lk sync.Locker = f7
	lk.Lock()
	fmt.Println("F7", f7.TryLock(), f7.Locker.(*sync.Mutex).TryLock())

	var p lib.Pair[int] = G1[int]{lib.Box[int]{1}, lib.Box[int]{2}}
	fmt.Println("G1", p.Get())
	p = &G1[int]{lib.Box[int]{1}, lib.Box[int]{2}}
	fmt.Println("G1p", p.Get())
	p = G3{lib.Box[int]{1}, lib.Box[int]{2}}
	fmt.Println("G3", p.Get())
	call("G2", G2[Other]{b, o})
	call("G2i", G2[Namer]{b, o})
	call("H1", H1{b, o})
	var q quiet = H2{q0{}, q9{}}
	fmt.Println("H2", q.hush())
	fmt.Println("gen", viaGen(A1{b, o}), viaGen(&A2{o, b}), viaGen(D1{o, b}), viaRet(A1{b, o}).Name())
	var x any = A1{b, o}
	fmt.Println("any", x.(Namer).Name(), x.(Both).Name(), x.(Sizer).Size())
	switch v := x.(type) {
	case Both:
		fmt.Println("switch", v.Name())
	}
	f := A1{b, o}.Name
	g := (*A2).Name
	fmt.Println("values", f(), g(&A2{o, b}), Namer.Name(A1{b, o}))
	m := map[string]Namer{"a": A1{b, o}, "b": A2{o, b}}
	s := []Namer{A1{b, o}, D1{o, b}}
	fmt.Println("lits", m["a"].Name(), m["b"].Name(), s[0].Name(), s[1].Name())
	ch := make(chan Namer, 1)
	ch <- A1{b, o}
	fmt.Println("chan", (<-ch).Name())
	anon := struct {
		Base
		Namer Namer
	}{b, o}
	call("anon", anon)
	mv := reflect.ValueOf(A1{b, o}).MethodByName("Name").Call(nil)
	fmt.Println("reflect", mv[0], reflect.TypeOf(A1{}).NumMethod(), reflect.TypeOf(C1{}).NumMethod())
}
