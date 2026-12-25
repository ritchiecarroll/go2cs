package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"testing"
)

type Shape interface{ Area() float64 }
type Named interface {
	Shape
	Name() string
}
type Sq struct{ S float64 }

func (s Sq) Area() float64  { return s.S * s.S }
func (s *Sq) Name() string  { return "sq" }
func (s *Sq) Scale(k float64) { s.S *= k }

type holder struct {
	Sh  Shape
	Any any
	Err error
	W   io.Writer
	M   map[string]Shape
	L   []Shape
	F   func(Shape) Shape
}

func reflectIface() {
	h := holder{M: map[string]Shape{}, L: make([]Shape, 2)}
	v := reflect.ValueOf(&h).Elem()
	v.FieldByName("Sh").Set(reflect.ValueOf(Sq{2}))
	fmt.Println(h.Sh.Area(), v.Field(0).Kind(), v.Field(0).Elem().Type(), v.Field(0).NumMethod())
	v.FieldByName("Sh").Set(reflect.ValueOf(&Sq{3}))
	fmt.Println(h.Sh.Area(), v.Field(0).Elem().Type())
	h.Sh.(*Sq).Scale(2)
	fmt.Println(h.Sh.Area(), h.Sh.(Named).Name())
	v.FieldByName("Any").Set(v.FieldByName("Sh"))
	fmt.Printf("%T %v\n", h.Any, h.Any == any(h.Sh))
	v.FieldByName("Err").Set(reflect.ValueOf(errors.New("x")))
	fmt.Println(h.Err, v.FieldByName("Err").Type(), v.FieldByName("Err").Elem().Type())
	v.FieldByName("Err").Set(reflect.Zero(v.FieldByName("Err").Type()))
	fmt.Println(h.Err == nil, v.FieldByName("Err").IsNil())
	v.FieldByName("M").SetMapIndex(reflect.ValueOf("a"), reflect.ValueOf(Sq{4}))
	fmt.Println(h.M["a"].Area(), v.FieldByName("M").MapIndex(reflect.ValueOf("a")).Kind())
	v.FieldByName("L").Index(1).Set(reflect.ValueOf(Sq{5}))
	fmt.Println(h.L[1].Area(), h.L[0] == nil, v.FieldByName("L").Index(1).Type())
	h.F = func(s Shape) Shape { return Sq{s.Area()} }
	r := v.FieldByName("F").Call([]reflect.Value{reflect.ValueOf(Sq{6})})
	fmt.Println(r[0].Kind(), r[0].Type(), r[0].Interface())
	c := reflect.ValueOf(Sq{7}).Convert(reflect.TypeFor[Shape]())
	fmt.Println(c.Kind(), c.Type(), c.Elem().Type(), c.Method(0).Call(nil)[0])
	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		v.FieldByName("Err").Set(reflect.ValueOf(Sq{1}))
	}()
	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		v.FieldByName("Sh").Set(reflect.ValueOf(3))
	}()
	n := reflect.New(reflect.TypeFor[Shape]()).Elem()
	fmt.Println(n.IsNil(), n.Type(), n.CanSet())
	n.Set(reflect.ValueOf(Sq{8}))
	fmt.Println(n.Interface(), n.Elem().Field(0).CanSet())
	s := reflect.MakeSlice(reflect.TypeFor[[]Shape](), 0, 2)
	s = reflect.Append(s, reflect.ValueOf(Sq{9}), reflect.ValueOf(&Sq{10}))
	for _, x := range s.Interface().([]Shape) {
		fmt.Printf("%T %v ", x, x.Area())
	}
	fmt.Println()
	fn := reflect.MakeFunc(reflect.TypeFor[func(Shape) Shape](), func(a []reflect.Value) []reflect.Value {
		fmt.Print(a[0].Kind(), " ", a[0].Type(), " ")
		return []reflect.Value{reflect.ValueOf(Sq{a[0].Interface().(Shape).Area()}).Convert(reflect.TypeFor[Shape]())}
	}).Interface().(func(Shape) Shape)
	fmt.Println(fn(Sq{2}))
}

func logs() {
	h := uint64(0)
	for _, x := range []float64{5e-324, 1e-310, 2.2250738585072014e-308, 0.1, 0.5, 0.99999999, 1, 1.0000001, 2, math.E, 10, 1e10, 1e300, math.MaxFloat64} {
		h = h*31 + math.Float64bits(math.Log(x))
		h = h*31 + math.Float64bits(math.Log10(x)) + math.Float64bits(math.Log2(x)) + math.Float64bits(math.Log1p(x))
		h = h*31 + math.Float64bits(math.Exp(-x/3)) + math.Float64bits(math.Pow(x, 0.3)) + math.Float64bits(math.Sqrt(x))
	}
	fmt.Printf("%x %v %v %v\n", h, math.Log(0), math.Log(-1), math.Log(math.Inf(1)))
}

func names(skip int) []string {
	pc := make([]uintptr, 32)
	n := runtime.Callers(skip+1, pc)
	fr := runtime.CallersFrames(pc[:n])
	var out []string
	for {
		f, more := fr.Next()
		if strings.HasPrefix(f.Function, "main.") {
			out = append(out, f.Function)
		}
		if !more {
			return out
		}
	}
}

func deep(n int) {
	if n == 0 {
		var m map[string]int
		m["x"] = 1
	}
	defer func() {}()
	deep(n - 1)
}
func mid() { defer func() { _ = 1 }(); deep(2) }

func frames() {
	func() {
		defer func() {
			r := recover()
			fmt.Println(r)
			for _, n := range names(1) {
				fmt.Println("  ", n)
			}
			st := string(debug.Stack())
			fmt.Println(strings.Contains(st, "main.deep"), strings.Contains(st, "main.mid"), strings.Count(st, "main.deep("))
		}()
		mid()
	}()
	func() {
		defer func() {
			defer func() { fmt.Println("inner", recover(), names(1)) }()
			fmt.Println("outer", recover())
			panic("again")
		}()
		panic(fmt.Errorf("w: %w", io.EOF))
	}()
}

type Gen[T any] struct {
	V    T
	Meta struct {
		A int
		B []T
	}
}

func asserts(x any) string {
	switch y := x.(type) {
	case Gen[int]:
		z := y.Meta
		z.A++
		return fmt.Sprint("int ", z, y)
	case Gen[string]:
		z := y.Meta
		z.B = append(z.B, "q")
		return fmt.Sprint("string ", z, y)
	case struct{ A int }:
		return fmt.Sprint("anon ", y.A)
	case []struct{ N string }:
		return fmt.Sprint("anons ", len(y), y[0].N)
	}
	return "none"
}

var later struct {
	X int
	E error
	fmt.Stringer
}

type str string

func (s str) String() string { return "<" + string(s) + ">" }

func anon() {
	var g Gen[int]
	g.Meta.A = 3
	g.Meta.B = []int{1}
	var gs Gen[string]
	fmt.Println(asserts(g), asserts(gs), asserts(struct{ A int }{4}), asserts([]struct{ N string }{{"n"}}), asserts(5))
	later.X = 2
	later.Stringer = str("in")
	fmt.Println(later.String(), later)
	var i fmt.Stringer = later
	fmt.Println(i)
	var loc struct {
		io.Reader
		n int
	}
	loc.Reader = strings.NewReader("abc")
	b, err := io.ReadAll(loc)
	fmt.Println(string(b), err)
	var r io.Reader = &loc
	_, ok := r.(io.Writer)
	fmt.Println(ok)
}

func structof() {
	t := reflect.StructOf([]reflect.StructField{
		{Name: "A", Type: reflect.TypeFor[int](), Tag: `json:"a"`},
		{Name: "B", Type: reflect.TypeFor[Shape]()},
		{Name: "C", Type: reflect.TypeFor[holder]()},
		{Name: "D", Type: reflect.TypeFor[[]str]()},
	})
	v := reflect.New(t).Elem()
	v.Field(0).SetInt(5)
	v.Field(1).Set(reflect.ValueOf(Sq{2}))
	v.Field(3).Set(reflect.ValueOf([]str{"z"}))
	fmt.Println(t.Field(2).Type, t.NumField(), v.Field(0), v.Field(1), v.Field(3), t.Field(0).Tag.Get("json"))
	fmt.Printf("%+v\n", v.Field(2).Field(0).IsNil())
}

func main() {
	fmt.Println(testing.Testing(), flag.Lookup("test.v") == nil, len(os.Args))
	reflectIface()
	logs()
	frames()
	anon()
	structof()
	c := reflect.TypeFor[<-chan int]()
	fmt.Println(c, c.ChanDir(), reflect.ChanOf(reflect.SendDir, c.Elem()), reflect.MakeChan(reflect.TypeFor[chan int](), 1).Type())
	var p *bool
	var b = true
	fmt.Println(p != nil && *p, (&b) != nil && *(&b))
	ks := []string{}
	for k := range map[any]int{1: 1, "a": 2, Sq{1}: 3, 2.5: 4} {
		ks = append(ks, fmt.Sprint(k))
	}
	sort.Strings(ks)
	fmt.Println(ks)
	ap := append([]byte("x"), ("hello"[1:3] + "zz")...)
	fmt.Println(string(ap))
}
