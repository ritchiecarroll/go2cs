// Func values whose type has an array or a one-way channel, where the place that puts them into an interface cannot
// see the type (generic code, containers of any, another package, reflect), and where two places must agree.
package main

import (
	"context"
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"

	"pf3/lib"
)

type box[T any] struct{ V T }

func id[T any](x T) T               { return x }
func toAny[T any](x T) any          { return x }
func first[T any](xs []T) any       { return xs[0] }
func wrap[T any](f func(T) int) any { return f }
func mk[T any]() func(T) int        { return func(T) int { return 1 } }
func typeOf[T any]() reflect.Type   { return reflect.TypeFor[T]() }

type R struct{ n int }

func (r R) Sum(a [2]int) int       { return a[0] + a[1] + r.n }
func (r *R) Feed(c chan<- int) int { return cap(c) + r.n }
func (r R) Wide(a [3]int) int      { return a[2] + r.n }

type summer interface{ Sum(a [2]int) int }

func show(label string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v\n", label, r)
		}
	}()
	fmt.Printf("%s: %s\n", label, f())
}

func kind(x any) string {
	switch f := x.(type) {
	case nil:
		return "nil interface"
	case func([3]int) int:
		if f == nil {
			return "3 nil"
		}
		return fmt.Sprint("3:", f([3]int{1, 2, 3}))
	case func([2]int) int:
		if f == nil {
			return "2 nil"
		}
		return fmt.Sprint("2:", f([2]int{1, 2}))
	case func(chan<- int) int:
		return "send"
	case func(<-chan int) int:
		return "recv"
	case func(chan int) int:
		return "both"
	case func(int) int:
		return "plain"
	}
	return fmt.Sprintf("other %T", x)
}

func all(x any) string {
	return fmt.Sprintf("%s | %T | %v | lib says 2 %v 3 %v", kind(x), x, reflect.TypeOf(x), lib.Is2(x), lib.Is3(x))
}

func main() {
	two := func(a [2]int) int { return a[0]*10 + a[1] }
	three := func(a [3]int) int { return a[0]*100 + a[1]*10 + a[2] }
	recv := func(c <-chan int) int { return cap(c) }
	send := func(c chan<- int) int { return cap(c) }
	var nil2 func([2]int) int
	var nil3 func([3]int) int
	t2, t3 := reflect.TypeOf(two), reflect.TypeOf(three)

	show("generic: identity, then to any here", func() string { return all(id(two)) + " || " + all(id(three)) })
	show("generic: to any inside", func() string {
		return all(toAny(two)) + " || " + all(toAny(three)) + " || " + all(toAny(recv)) + " || " + all(toAny(send))
	})
	show("generic: a nil func to any inside", func() string { return all(toAny(nil2)) + " || " + all(toAny(nil3)) })
	show("generic: first of a slice", func() string {
		return all(first([]func([2]int) int{two})) + " || " + all(first([]func([3]int) int{three}))
	})
	show("generic: a func over the type parameter", func() string { return all(wrap(two)) + " || " + all(wrap(three)) })
	show("generic: a func literal made inside", func() string { return all(mk[[2]int]()) + " || " + all(mk[[3]int]()) })
	show("generic: a field of a generic struct", func() string {
		b2, b3 := box[func([2]int) int]{two}, box[func([3]int) int]{three}
		return all(b2.V) + " || " + all(b3.V) + " || " + fmt.Sprintf("%T %T", b2, b3) + " || " + all(reflect.ValueOf(b2).Field(0).Interface())
	})
	show("generic: TypeFor in a generic function", func() string {
		a, b := typeOf[func([2]int) int](), typeOf[func([3]int) int]()
		return fmt.Sprint(a, " ", b, " ", a == t2, " ", b == t3, " ", a == b, " ", typeOf[func(<-chan int) int]() == reflect.TypeOf(recv), " ", typeOf[func(chan<- int) int]() == reflect.TypeOf(recv))
	})
	show("containers of any", func() string {
		l := []any{two, three, nil2, recv}
		m := map[string]any{"a": two, "b": three}
		var p sync.Pool
		p.Put(two)
		var av atomic.Value
		av.Store(three)
		ctx := context.WithValue(context.Background(), "k", two)
		c := make(chan any, 1)
		c <- three
		return kind(l[0]) + " " + kind(l[1]) + " " + kind(l[2]) + " " + kind(l[3]) + " | " + kind(m["a"]) + " " + kind(m["b"]) + " | " + kind(p.Get()) + " " + kind(av.Load()) + " " + kind(ctx.Value("k")) + " " + kind(<-c)
	})
	show("another package: its values here", func() string {
		h := lib.New()
		return all(h.Two) + " || " + all(h.Three) + " || " + all(h.Recv) + " || " + all(h.Send) + " || " + all(h.Plain)
	})
	show("another package: any made there, a nil made there, a slice and a map from there", func() string {
		return all(lib.AnyTwo()) + " || " + all(lib.AnyNilTwo()) + " || " + all(lib.Twos()[0]) + " || " + all(lib.Twos()[1]) + " || " + all(lib.ByName()["two"]) + " || " + all(lib.ByName()["three"])
	})
	show("another package: the types agree with the ones written here", func() string {
		h := reflect.TypeOf(lib.Handler{})
		return fmt.Sprint(h.Field(0).Type == t2, h.Field(1).Type == t3, h.Field(0).Type == h.Field(1).Type, reflect.TypeOf(lib.Two) == reflect.TypeOf(func() func([2]int) int { return nil }),
			reflect.TypeOf(lib.Two).Out(0) == t2, reflect.TypeOf(lib.Apply).In(0) == t2, reflect.TypeOf(lib.Apply).In(0) == t3, reflect.TypeOf(lib.Twos()).Elem() == t2, " ", h.Field(2).Type, " ", h.Field(3).Type, " ", h.Field(2).Type == h.Field(3).Type)
	})
	show("another package: a value from here applied there, by reflect too", func() string {
		r := reflect.ValueOf(lib.Apply).Call([]reflect.Value{reflect.ValueOf(two)})
		h := lib.New()
		hv := reflect.ValueOf(h).Elem()
		hv.Field(0).Set(reflect.ValueOf(two))
		return fmt.Sprint(lib.Apply(two), " ", r[0].Int(), " ", h.Two([2]int{7, 8}), " ", all(h.Two))
	})
	show("another package: a three set into a two by reflect", func() string {
		h := lib.New()
		reflect.ValueOf(h).Elem().Field(0).Set(reflect.ValueOf(three))
		return "set"
	})
	show("method values and expressions", func() string {
		r := R{n: 100}
		return all(r.Sum) + " || " + all(r.Wide) + " || " + all((&r).Feed) + " || " + fmt.Sprintf("%T | %T", R.Sum, (*R).Feed) + " || " + all(summer(r).Sum)
	})
	show("methods by reflect", func() string {
		r := &R{n: 100}
		v := reflect.ValueOf(r)
		s := ""
		for i := 0; i < v.NumMethod(); i++ {
			m := v.Method(i)
			s += fmt.Sprint(v.Type().Method(i).Name, " ", m.Type(), " ", v.Type().Method(i).Type, " ", all(m.Interface()), " ; ")
		}
		st := reflect.TypeFor[summer]()
		return s + fmt.Sprint(st.Method(0).Type, " ", st.Method(0).Type.In(0), " ", st.Method(0).Type == t2, " ", reflect.ValueOf(summer(R{})).Method(0).Type() == t2)
	})
	show("the same value, with and without the place that knows its type", func() string {
		st := struct{ F func([2]int) int }{two}
		a, b, c := any(two), any(st.F), toAny(two)
		return fmt.Sprint(reflect.TypeOf(a) == reflect.TypeOf(b), reflect.TypeOf(b) == reflect.TypeOf(c), " ", kind(a), kind(b), kind(c), " ", fmt.Sprintf("%T %T %T", a, b, c))
	})
	show("one value seen through an interface first, then from a field, then again", func() string {
		s := kind(toAny(three))
		st := struct{ F func([3]int) int }{three}
		s += " " + kind(st.F) + " " + kind(toAny(three)) + " " + kind(reflect.ValueOf(st).Field(0).Interface()) + " " + kind(toAny(st.F))
		return s
	})
	show("a nil func in an interface", func() string {
		st := struct {
			F func([2]int) int
			G func([3]int) int
		}{}
		a, b := any(st.F), any(st.G)
		return fmt.Sprint(a != nil, b != nil, " ", kind(a), " ", kind(b), " ", reflect.TypeOf(a) == t2, reflect.TypeOf(b) == t3, reflect.ValueOf(a).IsNil(), " ", reflect.DeepEqual(a, any(nil2)), reflect.DeepEqual(a, b), reflect.DeepEqual(a, nil))
	})
	show("two nil funcs of two types compared as interfaces", func() string {
		return fmt.Sprint(any(nil2) == any(nil3))
	})
	show("two funcs of one type compared as interfaces", func() string { return fmt.Sprint(any(nil2) == any(nil2)) })
	show("a func as a map key", func() string {
		m := map[any]int{}
		m[two] = 1
		return "stored"
	})
	show("reflect: FuncOf and MakeFunc, asked here and in the other package", func() string {
		ft := reflect.FuncOf([]reflect.Type{reflect.TypeFor[[2]int]()}, []reflect.Type{reflect.TypeFor[int]()}, false)
		f := reflect.MakeFunc(ft, func(a []reflect.Value) []reflect.Value {
			return []reflect.Value{reflect.ValueOf(int(a[0].Index(1).Int()))}
		})
		ft3 := reflect.FuncOf([]reflect.Type{reflect.TypeFor[[3]int]()}, []reflect.Type{reflect.TypeFor[int]()}, false)
		f3 := reflect.MakeFunc(ft3, func(a []reflect.Value) []reflect.Value { return []reflect.Value{reflect.ValueOf(9)} })
		return fmt.Sprint(ft == t2, ft3 == t3, " ") + all(f.Interface()) + " || " + all(f3.Interface()) + " || " + fmt.Sprint(lib.Apply(f.Interface().(func([2]int) int)))
	})
	show("reflect: a slice of funcs made by reflect, filled from two places", func() string {
		sv := reflect.MakeSlice(reflect.SliceOf(t2), 3, 3)
		sv.Index(0).Set(reflect.ValueOf(two))
		sv.Index(1).Set(reflect.ValueOf(lib.Two()))
		s := sv.Interface().([]func([2]int) int)
		return kind(s[0]) + " " + kind(s[1]) + " " + kind(s[2]) + " " + kind(sv.Index(2).Interface()) + " " + fmt.Sprintf("%T", sv.Interface())
	})
	show("reflect: Convert between a named and an unnamed func type", func() string {
		type H func([2]int) int
		type H3 func([3]int) int
		v := reflect.ValueOf(two).Convert(reflect.TypeFor[H]())
		back := v.Convert(t2)
		return fmt.Sprintf("%T %s %v %v %v", v.Interface(), kind(back.Interface()), t2.ConvertibleTo(reflect.TypeFor[H]()), t2.ConvertibleTo(reflect.TypeFor[H3]()), t3.ConvertibleTo(reflect.TypeFor[H]()))
	})
	show("eight goroutines put the same funcs into interfaces at once", func() string {
		h := lib.New()
		var wg sync.WaitGroup
		bad := int32(0)
		for g := 0; g < 8; g++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := 0; i < 20000; i++ {
					st := struct {
						A func([2]int) int
						B func([3]int) int
					}{h.Two, h.Three}
					if kind(st.A) != "2:2" || kind(st.B) != "3:3" || kind(toAny(st.A)) != "2:2" || !lib.Is2(h.Two) || lib.Is3(h.Two) {
						atomic.AddInt32(&bad, 1)
					}
				}
			}()
		}
		wg.Wait()
		return fmt.Sprint(bad)
	})
}
