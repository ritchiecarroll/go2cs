// reflect.StructOf and reflect.FuncOf with unexported types of three packages (this one, sub, other), of the
// standard library, and with exported ones. One line a unit. WU=<n> runs unit n alone and prints "<n> alive".
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"sync"
	"time"

	"ps1/other"
	"ps1/sub"
)

type route struct {
	Path string
	N    int
}

func (r route) Pattern() string { return r.Path }

type shower interface{ Pattern() string }
type routes []route
type handler func(route) route
type pair[K comparable, V any] struct {
	K K
	V V
}

type Shown struct{ N int }

func (s Shown) Via(r route) route { r.N += s.N; return r }
func (s Shown) Get() int          { return s.N }

var only, _ = strconv.Atoi(os.Getenv("WU"))
var unit int

func show(label string, f func() string) {
	unit++
	if only != 0 && only != unit {
		return
	}
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("%03d %s: PANIC %v\n", unit, label, r)
			}
		}()
		fmt.Printf("%03d %s: %s\n", unit, label, f())
	}()
}

func desc(v reflect.Value) string {
	switch v.Kind() {
	case reflect.Int, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.String:
		return strconv.Quote(v.String())
	case reflect.Struct:
		s := "{"
		for i := 0; i < v.NumField(); i++ {
			if i > 0 {
				s += " "
			}
			s += v.Type().Field(i).Name + ":" + desc(v.Field(i))
		}
		return s + "}"
	case reflect.Pointer:
		if v.IsNil() {
			return "nil"
		}
		return "&" + desc(v.Elem())
	case reflect.Interface:
		if v.IsNil() {
			return "nil"
		}
		return "i(" + desc(v.Elem()) + ")"
	case reflect.Slice, reflect.Array:
		s := "["
		for i := 0; i < v.Len(); i++ {
			if i > 0 {
				s += " "
			}
			s += desc(v.Index(i))
		}
		return s + "]"
	case reflect.Map:
		s := "map["
		it := v.MapRange()
		for it.Next() {
			s += desc(it.Key()) + ":" + desc(it.Value())
		}
		return s + "]"
	case reflect.Func:
		if v.IsNil() {
			return "func nil"
		}
		return "func"
	case reflect.Chan:
		return "chan len " + strconv.Itoa(v.Len())
	}
	return "?" + v.Kind().String()
}

func three(t reflect.Type) []reflect.StructField {
	return []reflect.StructField{{Name: "A", Type: reflect.TypeOf(0)}, {Name: "F", Type: t}, {Name: "Z", Type: reflect.TypeOf("")}}
}

// made: a struct { A int; F t; Z string } made by StructOf, filled, read, compared, used as a key and in containers.
func made(t reflect.Type, x reflect.Value) string {
	fs := three(t)
	st := reflect.StructOf(fs)
	v := reflect.New(st).Elem()
	v.Field(0).SetInt(41)
	v.Field(1).Set(x)
	v.Field(2).SetString("z")
	s := st.String() + " | " + desc(v) + " | " + fmt.Sprintf("%T", v.Field(1).Interface())
	s += fmt.Sprintf(" | same type %v, field type %v, again %v", v.Field(1).Type() == t, st.Field(1).Type == t, reflect.StructOf(fs) == st)
	s += fmt.Sprintf(" | zero %v", reflect.Zero(st).Field(1).IsZero())
	if st.Comparable() {
		w := reflect.New(st).Elem()
		w.Set(v)
		m := reflect.MakeMap(reflect.MapOf(st, reflect.TypeOf(0)))
		m.SetMapIndex(v, reflect.ValueOf(5))
		s += fmt.Sprintf(" | equal %v, as a key %v", v.Interface() == w.Interface(), m.MapIndex(w).IsValid())
	} else {
		s += " | not comparable"
	}
	sl := reflect.Append(reflect.MakeSlice(reflect.SliceOf(st), 0, 1), v)
	p := reflect.New(st)
	p.Elem().Set(v)
	outer := reflect.StructOf([]reflect.StructField{{Name: "In", Type: st}, {Name: "Ps", Type: reflect.SliceOf(reflect.PointerTo(st))}})
	o := reflect.New(outer).Elem()
	o.Field(0).Set(v)
	o.Field(1).Set(reflect.Append(o.Field(1), p))
	s += fmt.Sprintf(" | slice %v, pointer %v, inside another %v %v", desc(sl.Index(0).Field(1)) == desc(x), desc(p.Elem().Field(1)) == desc(x),
		desc(o.Field(0).Field(1)) == desc(x), desc(o.Field(1).Index(0).Elem().Field(1)) == desc(x))
	return s
}

// fn: func(t, int) t and func(int, ...t) int made by FuncOf, given bodies by MakeFunc, called; the first as a field of a made struct.
func fn(t reflect.Type, x reflect.Value) string {
	in, out := []reflect.Type{t, reflect.TypeOf(0)}, []reflect.Type{t}
	ft := reflect.FuncOf(in, out, false)
	f := reflect.MakeFunc(ft, func(a []reflect.Value) []reflect.Value { return a[:1] })
	r := f.Call([]reflect.Value{x, reflect.ValueOf(3)})
	vt := reflect.FuncOf([]reflect.Type{reflect.TypeOf(0), reflect.SliceOf(t)}, []reflect.Type{reflect.TypeOf(0)}, true)
	g := reflect.MakeFunc(vt, func(a []reflect.Value) []reflect.Value { return []reflect.Value{reflect.ValueOf(a[1].Len())} })
	n := g.Call([]reflect.Value{reflect.ValueOf(1), x, x})
	st := reflect.StructOf(three(ft))
	v := reflect.New(st).Elem()
	v.Field(1).Set(f)
	r2 := v.Field(1).Call([]reflect.Value{x, reflect.ValueOf(4)})
	return ft.String() + " | " + desc(r[0]) + " | " + vt.String() + " " + desc(n[0]) + " | " + st.String() + " " + fmt.Sprint(desc(r2[0]) == desc(x)) +
		fmt.Sprintf(" | again %v", reflect.FuncOf(in, out, false) == ft)
}

func embedded(name string, t reflect.Type, x reflect.Value, call string, args ...reflect.Value) string {
	st := reflect.StructOf([]reflect.StructField{{Name: name, Type: t, Anonymous: true}})
	v := reflect.New(st).Elem()
	v.Field(0).Set(x)
	s := st.String() + fmt.Sprintf(" | methods %d", st.NumMethod())
	for i := 0; i < st.NumMethod(); i++ {
		s += " " + st.Method(i).Name
	}
	m := v.MethodByName(call)
	if !m.IsValid() {
		return s + " | no " + call
	}
	r := m.Call(args)
	_, isGetter := v.Interface().(interface{ Get() int })
	return s + " | " + call + " " + desc(r[0]) + fmt.Sprintf(" | Get() int %v", isGetter)
}

type source struct {
	name string
	t    reflect.Type
	x    reflect.Value
}

func val(name string, x any) source { return source{name, reflect.TypeOf(x), reflect.ValueOf(x)} }

func sources() []source {
	type local struct{ N int }
	ch := make(chan route, 1)
	ch <- route{"c", 6}
	rp := &route{"pp", 9}
	hi := reflect.ValueOf(sub.HiddenIfacePtr()).Elem()
	var sh shower = route{"sh", 10}
	si := reflect.ValueOf(&sh).Elem()
	return []source{
		val("main, a struct", route{"p", 1}),
		val("main, a pointer", &route{"q", 2}),
		val("main, a slice", []route{{"r", 3}}),
		val("main, a map value", map[string]route{"k": {"s", 4}}),
		val("main, a map key", map[route]int{{"t", 5}: 1}),
		val("main, a func literal's type", func(r route) route { r.N++; return r }),
		val("main, a named func type", handler(func(r route) route { return r })),
		val("main, a channel", ch),
		val("main, an array", [2]route{{"a", 7}, {"b", 8}}),
		val("main, a named slice", routes{{"n", 9}}),
		val("main, a generic type with an unexported argument", pair[route, int]{route{"g", 1}, 2}),
		val("main, an unexported generic type with exported arguments", pair[int, string]{1, "x"}),
		val("main, an unnamed struct with an unexported field type", struct{ R route }{route{"u", 1}}),
		val("main, a type declared in a function", local{3}),
		{"main, an interface type", si.Type(), si},
		val("main, a pointer to a pointer", &rp),
		val("sub, a struct", sub.Hidden()),
		val("sub, a pointer", sub.HiddenPtr()),
		val("sub, a slice", sub.HiddenSlice()),
		val("sub, a map value", sub.HiddenMap()),
		val("sub, a map key", sub.HiddenKeyMap()),
		val("sub, a func literal's type", sub.HiddenFunc()),
		val("sub, a named func type", sub.HiddenNamedFunc()),
		val("sub, a channel", sub.HiddenChan()),
		val("sub, an array", sub.HiddenArray()),
		val("sub, a named slice", sub.HiddenList()),
		val("sub, an unexported generic type with an exported argument", sub.HiddenBox()),
		val("sub, an exported generic type with an unexported argument", sub.BoxOfHidden()),
		{"sub, an interface type", hi.Type(), hi},
		val("sub, an unnamed struct with an unexported field type", sub.Anon()),
		val("sub, a pointer to a pointer", sub.NestedPtr()),
		val("sub, a slice of maps of slices of pointers", sub.SliceOfMaps()),
		val("other, a defined int", other.Secret()),
		val("the library, a pointer to an unexported struct", errors.New("e")),
		val("the library, an unexported struct", context.Background()),
		val("exported, int", 42),
		val("exported, string", "s"),
		val("exported, a slice of int", []int{1}),
		val("exported, a map", map[string]int{"a": 1}),
		val("exported, time.Duration", time.Duration(5)),
		val("exported, a struct of sub", sub.Pub{N: 1}),
		val("exported, a struct of other", other.Open{X: 3}),
		val("exported, a struct of main", Shown{4}),
		val("exported, a func", func(i int) int { return i }),
		val("main again, a struct", route{"again", 11}),
	}
}

func main() {
	srcs := sources()
	for _, s := range srcs {
		show("field: "+s.name, func() string { return made(s.t, s.x) })
	}
	for _, s := range srcs {
		show("func: "+s.name, func() string { return fn(s.t, s.x) })
	}
	routeT, hiddenT, secretT := reflect.TypeOf(route{}), reflect.TypeOf(sub.Hidden()), reflect.TypeOf(other.Secret())
	show("written out: the made struct and the same struct in the source", func() string {
		type written = struct {
			A int
			F route
			Z string
		}
		st := reflect.StructOf(three(routeT))
		v := reflect.New(st).Elem()
		v.Field(1).Set(reflect.ValueOf(route{"w", 1}))
		w, ok := v.Interface().(written)
		back := reflect.New(reflect.TypeOf(written{})).Elem()
		back.Set(v)
		c := reflect.ValueOf(written{2, route{"x", 3}, "y"}).Convert(st)
		return fmt.Sprintf("identical %v, assertion %v %v, set %v, convert %v", st == reflect.TypeOf(written{}), ok, w.F.Path, desc(back), desc(c))
	})
	show("written out: the made func type and the same in the source", func() string {
		ft := reflect.FuncOf([]reflect.Type{routeT}, []reflect.Type{routeT}, false)
		f := reflect.MakeFunc(ft, func(a []reflect.Value) []reflect.Value { return a })
		g, ok := f.Interface().(func(route) route)
		return fmt.Sprintf("identical %v, assertion %v %v", ft == reflect.TypeOf((func(route) route)(nil)), ok, g(route{"f", 1}).Path)
	})
	show("embedded: an exported type of sub with exported methods only", func() string {
		return embedded("Clean", reflect.TypeOf(sub.Clean{}), reflect.ValueOf(sub.Clean{N: 5}), "Get")
	})
	show("embedded: an exported type of sub, a method that takes its unexported type", func() string {
		return embedded("Pub", reflect.TypeOf(sub.Pub{}), reflect.ValueOf(sub.Pub{N: 5}), "Wrap", reflect.ValueOf(sub.Hidden()))
	})
	show("embedded: the same, its plain method", func() string {
		return embedded("Pub", reflect.TypeOf(sub.Pub{}), reflect.ValueOf(sub.Pub{N: 5}), "Get")
	})
	show("embedded: a pointer to the same", func() string {
		return embedded("Pub", reflect.TypeOf(&sub.Pub{}), reflect.ValueOf(&sub.Pub{N: 6}), "Wrap", reflect.ValueOf(sub.Hidden()))
	})
	show("embedded: an exported type of main, a method that takes an unexported type", func() string {
		return embedded("Shown", reflect.TypeOf(Shown{}), reflect.ValueOf(Shown{2}), "Via", reflect.ValueOf(route{"v", 1}))
	})
	show("embedded: an unexported type of sub under an exported name", func() string {
		return embedded("Hidden", hiddenT, reflect.ValueOf(sub.Hidden()), "Name")
	})
	show("embedded: an unexported type of main under an exported name", func() string {
		return embedded("Route", routeT, reflect.ValueOf(route{"e", 1}), "Pattern")
	})
	show("embedded: an unexported name with its package path", func() string {
		st := reflect.StructOf([]reflect.StructField{{Name: "route", PkgPath: "main", Type: routeT, Anonymous: true}})
		return st.String()
	})
	show("two packages' unexported types in one struct, then an all-exported one", func() string {
		st := reflect.StructOf([]reflect.StructField{{Name: "R", Type: routeT}, {Name: "H", Type: hiddenT}, {Name: "S", Type: secretT}})
		v := reflect.New(st).Elem()
		v.Field(0).Set(reflect.ValueOf(route{"two", 2}))
		v.Field(1).Set(reflect.ValueOf(sub.Hidden()))
		v.Field(2).Set(reflect.ValueOf(other.Secret()))
		ex := reflect.StructOf([]reflect.StructField{{Name: "I", Type: reflect.TypeOf(0)}, {Name: "P", Type: reflect.TypeOf(sub.Pub{})}})
		return st.String() + " " + desc(v) + " | " + ex.String() + " " + desc(reflect.New(ex).Elem())
	})
	show("300 different structs, the three packages in turn", func() string {
		ts := []reflect.Type{routeT, hiddenT, secretT}
		xs := []reflect.Value{reflect.ValueOf(route{"many", 1}), reflect.ValueOf(sub.Hidden()), reflect.ValueOf(other.Secret())}
		var first reflect.Type
		var firstV reflect.Value
		ok := 0
		for i := 0; i < 300; i++ {
			st := reflect.StructOf([]reflect.StructField{{Name: "F" + strconv.Itoa(i), Type: ts[i%3]}, {Name: "N", Type: reflect.TypeOf(0)}})
			v := reflect.New(st).Elem()
			v.Field(0).Set(xs[i%3])
			v.Field(1).SetInt(int64(i))
			if desc(v.Field(0)) == desc(xs[i%3]) && v.Field(1).Int() == int64(i) {
				ok++
			}
			if i == 0 {
				first, firstV = st, v
			}
		}
		again := reflect.StructOf([]reflect.StructField{{Name: "F0", Type: routeT}, {Name: "N", Type: reflect.TypeOf(0)}})
		firstV.Field(0).Set(reflect.ValueOf(route{"late", 2}))
		return fmt.Sprintf("%d right, the first again %v, the first value still usable %v", ok, again == first, desc(firstV))
	})
	show("300 different func types, the three packages in turn", func() string {
		ts := []reflect.Type{routeT, hiddenT, secretT}
		xs := []reflect.Value{reflect.ValueOf(route{"many", 1}), reflect.ValueOf(sub.Hidden()), reflect.ValueOf(other.Secret())}
		ok := 0
		for i := 0; i < 300; i++ {
			in := []reflect.Type{ts[i%3]}
			for j := 0; j < 1+i/3; j++ {
				in = append(in, reflect.TypeOf(0))
			}
			ft := reflect.FuncOf(in, []reflect.Type{ts[(i+1)%3]}, false)
			f := reflect.MakeFunc(ft, func(a []reflect.Value) []reflect.Value { return []reflect.Value{xs[(i+1)%3]} })
			args := []reflect.Value{xs[i%3]}
			for j := 0; j < 1+i/3; j++ {
				args = append(args, reflect.ValueOf(j))
			}
			if desc(f.Call(args)[0]) == desc(xs[(i+1)%3]) {
				ok++
			}
		}
		return fmt.Sprintf("%d right", ok)
	})
	show("eight goroutines, 40 structs each, 10 of them the same in all", func() string {
		ts := []reflect.Type{routeT, hiddenT, secretT}
		xs := []reflect.Value{reflect.ValueOf(route{"g", 1}), reflect.ValueOf(sub.Hidden()), reflect.ValueOf(other.Secret())}
		var wg sync.WaitGroup
		shared := make([][]reflect.Type, 8)
		oks := make([]int, 8)
		for g := 0; g < 8; g++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() { recover() }()
				for i := 0; i < 40; i++ {
					name := "G" + strconv.Itoa(g) + "x" + strconv.Itoa(i)
					if i < 10 {
						name = "Shared" + strconv.Itoa(i)
					}
					st := reflect.StructOf([]reflect.StructField{{Name: name, Type: ts[i%3]}, {Name: "Fn", Type: reflect.FuncOf([]reflect.Type{ts[(i+g)%3]}, nil, false)}})
					v := reflect.New(st).Elem()
					v.Field(0).Set(xs[i%3])
					if desc(v.Field(0)) == desc(xs[i%3]) {
						oks[g]++
					}
					if i < 10 {
						shared[g] = append(shared[g], st)
					}
				}
			}()
		}
		wg.Wait()
		total, same := 0, true
		for g := 0; g < 8; g++ {
			total += oks[g]
			if len(shared[g]) != 10 {
				same = false
			}
		}
		return fmt.Sprintf("%d right, every goroutine made its ten %v", total, same)
	})
	show("containers of an unexported type made by reflect, no StructOf", func() string {
		sl := reflect.Append(reflect.MakeSlice(reflect.SliceOf(hiddenT), 0, 1), reflect.ValueOf(sub.Hidden()))
		m := reflect.MakeMap(reflect.MapOf(hiddenT, routeT))
		m.SetMapIndex(reflect.ValueOf(sub.Hidden()), reflect.ValueOf(route{"m", 1}))
		a := reflect.New(reflect.ArrayOf(2, secretT)).Elem()
		a.Index(1).Set(reflect.ValueOf(other.Secret()))
		c := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, hiddenT), 1)
		c.Send(reflect.ValueOf(sub.Hidden()))
		p := reflect.New(reflect.PointerTo(hiddenT)).Elem()
		return desc(sl) + " " + desc(m) + " " + desc(a) + " " + desc(c) + " " + desc(p) + " " + sl.Type().String() + " " + m.Type().String()
	})
	show("an all-exported struct at the end", func() string {
		return made(reflect.TypeOf(sub.Pub{}), reflect.ValueOf(sub.Pub{N: 8})) + " " + strconv.Itoa(sub.Low(sub.Pub{}))
	})
	if only != 0 {
		fmt.Printf("%03d alive\n", only)
	}
}
