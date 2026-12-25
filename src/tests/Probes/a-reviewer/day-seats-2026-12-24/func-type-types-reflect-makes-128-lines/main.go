// Types that reflect makes over a func type with an array or a one-way channel: StructOf, SliceOf, MapOf, ChanOf,
// PointerTo, ArrayOf and FuncOf. Is the made type the written one, are two lengths two types, and can it be used.
// The func type itself is taken from four places: a literal, a declared struct's field, TypeFor, a slice's element.
package main

import (
	"fmt"
	"reflect"
)

type decl struct {
	Two   func([2]int) int
	Three func([3]int) int
	Recv  func(<-chan int) int
	Send  func(chan<- int) int
	Plain func(int) int
}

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
	case func([3]int) int:
		if f == nil {
			return "3nil"
		}
		return fmt.Sprint("3:", f([3]int{1, 2, 3}))
	case func([2]int) int:
		if f == nil {
			return "2nil"
		}
		return fmt.Sprint("2:", f([2]int{1, 2}))
	case func(chan<- int) int:
		return "send"
	case func(<-chan int) int:
		return "recv"
	case func(int) int:
		return "plain"
	}
	return fmt.Sprintf("other %T", x)
}

type sub struct {
	name    string
	t       reflect.Type // the func type under test, from one place
	other   reflect.Type // the func type that shares its C# delegate
	f, g    reflect.Value
	written map[string]reflect.Type
}

func run(place string, s sub) {
	p := place + ", " + s.name
	show(p+": StructOf", func() string {
		st := reflect.StructOf([]reflect.StructField{{Name: "F", Type: s.t}})
		so := reflect.StructOf([]reflect.StructField{{Name: "F", Type: s.other}})
		v := reflect.New(st).Elem()
		v.Field(0).Set(s.f)
		out := fmt.Sprintf("%v | field is the type %v, its text %v | the written struct %v | the other length's struct %v | again %v | %s | %T", st, st.Field(0).Type == s.t, st.Field(0).Type, st == s.written["struct"], st == so, reflect.StructOf([]reflect.StructField{{Name: "F", Type: s.t}}) == st, kind(v.Field(0).Interface()), v.Interface())
		func() {
			defer func() { out += fmt.Sprint(" | the other set: ", recover()) }()
			v.Field(0).Set(s.g)
		}()
		return out
	})
	show(p+": SliceOf", func() string {
		st := reflect.SliceOf(s.t)
		v := reflect.MakeSlice(st, 2, 2)
		v.Index(0).Set(s.f)
		out := fmt.Sprintf("%v | elem is the type %v | the written slice %v | the other length's %v | %s %s | %T", st, st.Elem() == s.t, st == s.written["slice"], st == reflect.SliceOf(s.other), kind(v.Index(0).Interface()), kind(v.Index(1).Interface()), v.Interface())
		func() {
			defer func() { out += fmt.Sprint(" | the other set: ", recover()) }()
			v.Index(1).Set(s.g)
		}()
		return out + fmt.Sprint(" | appended: ", kind(reflect.Append(v, s.f).Index(2).Interface()))
	})
	show(p+": MapOf", func() string {
		mt := reflect.MapOf(reflect.TypeFor[string](), s.t)
		m := reflect.MakeMap(mt)
		m.SetMapIndex(reflect.ValueOf("k"), s.f)
		out := fmt.Sprintf("%v | elem is the type %v | the written map %v | the other length's %v | %s | %T", mt, mt.Elem() == s.t, mt == s.written["map"], mt == reflect.MapOf(reflect.TypeFor[string](), s.other), kind(m.MapIndex(reflect.ValueOf("k")).Interface()), m.Interface())
		func() {
			defer func() { out += fmt.Sprint(" | the other set: ", recover()) }()
			m.SetMapIndex(reflect.ValueOf("o"), s.g)
		}()
		return out
	})
	show(p+": ChanOf", func() string {
		ct := reflect.ChanOf(reflect.BothDir, s.t)
		c := reflect.MakeChan(ct, 2)
		c.Send(s.f)
		x, _ := c.Recv()
		out := fmt.Sprintf("%v | elem is the type %v | the written chan %v | the other length's %v | %s | %T", ct, ct.Elem() == s.t, ct == s.written["chan"], ct == reflect.ChanOf(reflect.BothDir, s.other), kind(x.Interface()), c.Interface())
		func() {
			defer func() { out += fmt.Sprint(" | the other sent: ", recover()) }()
			c.Send(s.g)
		}()
		return out
	})
	show(p+": PointerTo and New", func() string {
		pt := reflect.PointerTo(s.t)
		n := reflect.New(s.t)
		n.Elem().Set(s.f)
		out := fmt.Sprintf("%v | elem is the type %v | the written pointer %v | the other length's %v | New's type is it %v | %s | %T", pt, pt.Elem() == s.t, pt == s.written["pointer"], pt == reflect.PointerTo(s.other), n.Type() == pt, kind(n.Elem().Interface()), n.Interface())
		func() {
			defer func() { out += fmt.Sprint(" | the other set: ", recover()) }()
			n.Elem().Set(s.g)
		}()
		return out
	})
	show(p+": ArrayOf", func() string {
		at := reflect.ArrayOf(2, s.t)
		v := reflect.New(at).Elem()
		v.Index(1).Set(s.f)
		return fmt.Sprintf("%v | elem is the type %v | the written array %v | the other length's %v | %s %s | %T", at, at.Elem() == s.t, at == s.written["array"], at == reflect.ArrayOf(2, s.other), kind(v.Index(0).Interface()), kind(v.Index(1).Interface()), v.Interface())
	})
	show(p+": FuncOf over it", func() string {
		ft := reflect.FuncOf([]reflect.Type{s.t}, []reflect.Type{s.t}, false)
		f := reflect.MakeFunc(ft, func(a []reflect.Value) []reflect.Value { return a })
		r := f.Call([]reflect.Value{s.f})
		out := fmt.Sprintf("%v | in is the type %v, out %v | the written func %v | the other length's %v | %s | %T", ft, ft.In(0) == s.t, ft.Out(0) == s.t, ft == s.written["func"], ft == reflect.FuncOf([]reflect.Type{s.other}, []reflect.Type{s.other}, false), kind(r[0].Interface()), f.Interface())
		func() {
			defer func() { out += fmt.Sprint(" | the other passed: ", recover()) }()
			f.Call([]reflect.Value{s.g})
		}()
		return out
	})
	show(p+": Zero, New, Convert, assignable", func() string {
		z := reflect.Zero(s.t)
		c := s.f.Convert(s.t)
		return fmt.Sprintf("%s %s | to itself %v, to the other %v, convertible to the other %v, the other is it %v", kind(z.Interface()), kind(c.Interface()), s.t.AssignableTo(s.t), s.t.AssignableTo(s.other), s.t.ConvertibleTo(s.other), s.t == s.other)
	})
}

func main() {
	two := func(a [2]int) int { return a[0]*10 + a[1] }
	three := func(a [3]int) int { return a[0]*100 + a[1]*10 + a[2] }
	recv := func(c <-chan int) int { return cap(c) }
	send := func(c chan<- int) int { return cap(c) }
	plain := func(i int) int { return i }
	plain2 := func(s string) int { return len(s) }
	d := reflect.TypeFor[decl]()
	w2 := map[string]reflect.Type{"struct": reflect.TypeOf(struct{ F func([2]int) int }{}), "slice": reflect.TypeOf([]func([2]int) int{}), "map": reflect.TypeOf(map[string]func([2]int) int{}),
		"chan": reflect.TypeOf(make(chan func([2]int) int)), "pointer": reflect.TypeOf((*func([2]int) int)(nil)), "array": reflect.TypeOf([2]func([2]int) int{}), "func": reflect.TypeOf(func(func([2]int) int) func([2]int) int { return nil })}
	w3 := map[string]reflect.Type{"struct": reflect.TypeOf(struct{ F func([3]int) int }{}), "slice": reflect.TypeOf([]func([3]int) int{}), "map": reflect.TypeOf(map[string]func([3]int) int{}),
		"chan": reflect.TypeOf(make(chan func([3]int) int)), "pointer": reflect.TypeOf((*func([3]int) int)(nil)), "array": reflect.TypeOf([2]func([3]int) int{}), "func": reflect.TypeOf(func(func([3]int) int) func([3]int) int { return nil })}
	wr := map[string]reflect.Type{"struct": reflect.TypeOf(struct{ F func(<-chan int) int }{}), "slice": reflect.TypeOf([]func(<-chan int) int{}), "map": reflect.TypeOf(map[string]func(<-chan int) int{}),
		"chan": reflect.TypeOf(make(chan func(<-chan int) int)), "pointer": reflect.TypeOf((*func(<-chan int) int)(nil)), "array": reflect.TypeOf([2]func(<-chan int) int{}), "func": reflect.TypeOf(func(func(<-chan int) int) func(<-chan int) int { return nil })}
	wp := map[string]reflect.Type{"struct": reflect.TypeOf(struct{ F func(int) int }{}), "slice": reflect.TypeOf([]func(int) int{}), "map": reflect.TypeOf(map[string]func(int) int{}),
		"chan": reflect.TypeOf(make(chan func(int) int)), "pointer": reflect.TypeOf((*func(int) int)(nil)), "array": reflect.TypeOf([2]func(int) int{}), "func": reflect.TypeOf(func(func(int) int) func(int) int { return nil })}
	v2, v3, vr, vs, vp, vq := reflect.ValueOf(two), reflect.ValueOf(three), reflect.ValueOf(recv), reflect.ValueOf(send), reflect.ValueOf(plain), reflect.ValueOf(plain2)

	places := []struct {
		name               string
		t2, t3, tr, ts, tp reflect.Type
	}{
		{"a literal", reflect.TypeOf(two), reflect.TypeOf(three), reflect.TypeOf(recv), reflect.TypeOf(send), reflect.TypeOf(plain)},
		{"a declared struct's field", d.Field(0).Type, d.Field(1).Type, d.Field(2).Type, d.Field(3).Type, d.Field(4).Type},
		{"TypeFor", reflect.TypeFor[func([2]int) int](), reflect.TypeFor[func([3]int) int](), reflect.TypeFor[func(<-chan int) int](), reflect.TypeFor[func(chan<- int) int](), reflect.TypeFor[func(int) int]()},
		{"a slice's element", reflect.TypeOf([]func([2]int) int{}).Elem(), reflect.TypeOf([]func([3]int) int{}).Elem(), reflect.TypeOf([]func(<-chan int) int{}).Elem(), reflect.TypeOf([]func(chan<- int) int{}).Elem(), reflect.TypeOf([]func(int) int{}).Elem()},
	}
	for _, pl := range places {
		run(pl.name, sub{"an array of two", pl.t2, pl.t3, v2, v3, w2})
		run(pl.name, sub{"an array of three", pl.t3, pl.t2, v3, v2, w3})
		run(pl.name, sub{"a receive-only channel", pl.tr, pl.ts, vr, vs, wr})
		run(pl.name, sub{"an ordinary func", pl.tp, reflect.TypeOf(plain2), vp, vq, wp})
	}
}
