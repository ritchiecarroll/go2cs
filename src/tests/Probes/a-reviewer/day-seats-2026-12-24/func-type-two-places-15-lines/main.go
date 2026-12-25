// One func value seen from two places that say different amounts about its type: generic code (which does not know
// the length of T) and a place that writes the type out; slots of written types and of types reflect makes; and a
// func that an interface value already holds when another place reads it. No type switch.
package main

import (
	"fmt"
	"reflect"
	"sync"
)

func show(label string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v\n", label, r)
		}
	}()
	fmt.Printf("%s: %s\n", label, f())
}

func kind(x any) string {
	s := fmt.Sprintf("%T", x)
	if f, ok := x.(func([3]int) int); ok {
		s += fmt.Sprint(" three=", f != nil && f([3]int{1, 2, 3}) == 301)
	}
	if f, ok := x.(func([2]int) int); ok {
		s += fmt.Sprint(" two=", f != nil && f([2]int{1, 2}) == 201)
	}
	if _, ok := x.(func([3]int, [2]int) int); ok {
		s += " three,two"
	}
	if _, ok := x.(func([2]int, [2]int) int); ok {
		s += " two,two"
	}
	if _, ok := x.(func(chan<- int, <-chan int) int); ok {
		s += " send,recv"
	}
	if _, ok := x.(func(<-chan int, <-chan int) int); ok {
		s += " recv,recv"
	}
	return s
}

// wrap makes a func in generic code: its own record has no length for T.
func wrap[T any](f func(T) int) func(T) int { return func(x T) int { return f(x) } }

// wrapAny is wrap, and converts the func to an interface value inside the generic code first.
func wrapAny[T any](f func(T) int) (func(T) int, any) {
	g := func(x T) int { return f(x) }
	return g, g
}

func pairOf[T any]() func(T, [2]int) int    { return func(T, [2]int) int { return 0 } }
func dirOf[T any]() func(T, <-chan int) int { return func(T, <-chan int) int { return 0 } }
func insideAny[T any](f T) any              { return f }

type holder struct {
	Two   func([2]int) int
	Three func([3]int) int
}

func main() {
	two := func(a [2]int) int { return len(a)*100 + a[0] }
	three := func(a [3]int) int { return len(a)*100 + a[0] }

	show("01 made in generic code, then written out", func() string {
		g2, g3 := wrap(two), wrap(three)
		return kind(g2) + " | " + kind(g3)
	})
	show("02 converted inside generic code first, then outside", func() string {
		g3, in3 := wrapAny(three)
		g2, in2 := wrapAny(two)
		return kind(in3) + " | " + kind(g3) + " | " + kind(in3) + " || " + kind(in2) + " | " + kind(g2) + " | " + kind(in2)
	})
	show("03 converted outside first, then inside generic code", func() string {
		g3 := wrap(three)
		out := kind(g3)
		return out + " | " + kind(insideAny(g3)) + " | " + kind(g3)
	})
	show("04 T and an array: generic code knows one of two lengths", func() string {
		p3, p2 := pairOf[[3]int](), pairOf[[2]int]()
		return kind(insideAny(p3)) + " | " + kind(p3) + " | " + kind(insideAny(p3)) + " || " + kind(p2) + " | " + kind(insideAny(p2))
	})
	show("05 T and a one-way channel: generic code knows one of two directions", func() string {
		ds, dr := dirOf[chan<- int](), dirOf[<-chan int]()
		return kind(insideAny(ds)) + " | " + kind(ds) + " | " + kind(insideAny(ds)) + " || " + kind(dr) + " | " + kind(insideAny(dr))
	})
	show("06 a func from generic code read out of a written struct's field", func() string {
		h := holder{wrap(two), wrap(three)}
		v := reflect.ValueOf(h)
		return kind(v.Field(0).Interface()) + " | " + kind(v.Field(1).Interface()) + " | " + kind(h.Two) + " | " + kind(h.Three)
	})
	show("07 out of a slice, a map, a pointer, an array, a channel", func() string {
		g := wrap(three)
		s := []func([3]int) int{g}
		m := map[string]func([3]int) int{"k": g}
		a := [1]func([3]int) int{g}
		c := make(chan func([3]int) int, 1)
		c <- g
		r, _ := reflect.ValueOf(c).Recv()
		return kind(reflect.ValueOf(s).Index(0).Interface()) + " | " + kind(reflect.ValueOf(m).MapIndex(reflect.ValueOf("k")).Interface()) + " | " +
			kind(reflect.ValueOf(&g).Elem().Interface()) + " | " + kind(reflect.ValueOf(a).Index(0).Interface()) + " | " + kind(r.Interface())
	})
	show("08 out of a slice reflect made over the type", func() string {
		g := wrap(three)
		t3 := reflect.TypeOf(three)
		s := reflect.MakeSlice(reflect.SliceOf(t3), 1, 1)
		s.Index(0).Set(reflect.ValueOf(g))
		st := reflect.StructOf([]reflect.StructField{{Name: "F", Type: t3}})
		v := reflect.New(st).Elem()
		v.Field(0).Set(reflect.ValueOf(wrap(three)))
		return kind(s.Index(0).Interface()) + " | " + kind(v.Field(0).Interface()) + " | " + fmt.Sprint(st)
	})
	show("09 an interface value that already holds the func, StructOf between", func() string {
		w2 := reflect.TypeOf(struct{ G func([2]int) int }{})
		_ = reflect.TypeOf(struct{ G func([3]int) int }{})
		own := wrap(three)
		var held any = own
		before := kind(held)
		s3 := reflect.StructOf([]reflect.StructField{{Name: "G", Type: reflect.TypeOf(three)}})
		v := reflect.New(s3).Elem()
		v.Field(0).Set(reflect.ValueOf(own))
		x := v.Field(0).Interface()
		return before + " | " + kind(x) + " | " + kind(held) + " | " + kind(own) + " | the two-struct " + fmt.Sprint(s3 == w2)
	})
	show("10 a three set where a two belongs: Go refuses", func() string {
		h := holder{}
		var held any = three
		out := ""
		func() {
			defer func() { out += fmt.Sprint("set: ", recover() != nil) }()
			reflect.ValueOf(&h).Elem().Field(0).Set(reflect.ValueOf(three))
		}()
		if h.Two != nil {
			out += " | read back: " + kind(reflect.ValueOf(h).Field(0).Interface())
		}
		return out + " | " + kind(held) + " | " + kind(three)
	})
	show("11 a func from generic code that was never converted, set where a two belongs", func() string {
		type inner struct{ F func([3]int) int }
		in := inner{wrap(three)}
		h := holder{}
		out := ""
		func() {
			defer func() { out += fmt.Sprint("set: ", recover() != nil) }()
			reflect.ValueOf(&h).Elem().Field(0).Set(reflect.ValueOf(in).Field(0))
		}()
		return out + " | " + kind(reflect.ValueOf(in).Field(0).Interface()) + " | " + kind(in.F)
	})
	show("12 MakeFunc over each type, read back and from a slot", func() string {
		t2, t3 := reflect.TypeOf(two), reflect.TypeOf(three)
		m3 := reflect.MakeFunc(t3, func(a []reflect.Value) []reflect.Value {
			return []reflect.Value{reflect.ValueOf(a[0].Len()*100 + int(a[0].Index(0).Int()))}
		})
		m2 := reflect.MakeFunc(t2, func(a []reflect.Value) []reflect.Value {
			return []reflect.Value{reflect.ValueOf(a[0].Len()*100 + int(a[0].Index(0).Int()))}
		})
		h := holder{}
		reflect.ValueOf(&h).Elem().Field(1).Set(m3)
		reflect.ValueOf(&h).Elem().Field(0).Set(m2)
		return kind(m3.Interface()) + " | " + kind(m2.Interface()) + " | " + kind(h.Three) + " | " + kind(h.Two) + " | " + kind(reflect.ValueOf(h).Field(1).Interface())
	})
	show("13 a nil func from generic code in slots", func() string {
		var n3 func([3]int) int
		h := holder{}
		s := []func([3]int) int{nil}
		return kind(insideAny(n3)) + " | " + kind(reflect.ValueOf(h).Field(1).Interface()) + " | " + kind(reflect.ValueOf(h).Field(0).Interface()) + " | " + kind(reflect.ValueOf(s).Index(0).Interface())
	})
	show("14 eight goroutines read one func from eight slots at once", func() string {
		g := wrap(three)
		h := holder{Three: g}
		s := []func([3]int) int{g}
		var wg sync.WaitGroup
		res := make([]string, 8)
		for i := range res {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := 0; j < 200; j++ {
					if i%2 == 0 {
						res[i] = kind(reflect.ValueOf(h).Field(1).Interface())
					} else {
						res[i] = kind(reflect.ValueOf(s).Index(0).Interface())
					}
				}
			}()
		}
		wg.Wait()
		same := true
		for _, r := range res {
			same = same && r == res[0]
		}
		return fmt.Sprint(res[0], " | all the same ", same)
	})
	show("15 DeepEqual and a map keyed by the type", func() string {
		g := wrap(three)
		m := map[reflect.Type]string{reflect.TypeOf(two): "two", reflect.TypeOf(three): "three"}
		return fmt.Sprint(m[reflect.TypeOf(g)], " ", m[reflect.TypeOf(wrap(two))], " ", len(m), " ", reflect.TypeOf(g) == reflect.TypeOf(three), " ", reflect.DeepEqual(g, three), " ", reflect.DeepEqual(holder{}, holder{}))
	})
}
