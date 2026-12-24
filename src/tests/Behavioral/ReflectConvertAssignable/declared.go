package main

import (
	"errors"
	"fmt"
	"reflect"
)

// A Value read out of an interface variable, field or element has that interface as its type. Assignment and conversion ask
// the declared interface, never the value held: what it holds may have every method of the target, or be the target's own
// type, and Go refuses all the same.
type holder struct {
	Z zeroer
	A any
	N zeroer
	E interface{ Error() string }
}

type failure struct{ text string }

func (f *failure) Error() string { return f.text }

func (f *failure) IsZero() bool { return f == nil }

func (f *failure) String() string { return "failure" }

func declared() {
	h := holder{Z: number{5}, A: 6, E: errors.New("held")}
	fields := reflect.ValueOf(&h).Elem()
	z, a, null, e := fields.Field(0), fields.Field(1), fields.Field(2), fields.Field(3)
	slot := func(p any) reflect.Value { return reflect.ValueOf(p).Elem() }

	var s fmt.Stringer
	var wide zeroStringer
	var also alsoZeroer
	var n number
	var i int
	var p *failure
	var err error
	var empty any

	attempt("Set a wider interface", func() any { slot(&s).Set(z); return s })
	attempt("Set the wider one of both", func() any { slot(&wide).Set(z); return wide })
	attempt("Set from any", func() any { slot(&s).Set(a); return s })
	attempt("Set the type held", func() any { slot(&n).Set(z); return n })
	attempt("Set an int from any", func() any { slot(&i).Set(a); return i })
	attempt("Set from a nil interface", func() any { slot(&s).Set(null); return s })
	attempt("Set a pointer from a nil interface", func() any { slot(&p).Set(null); return p == nil })
	h.N = (*failure)(nil)
	attempt("Set from a typed nil", func() any { slot(&err).Set(null); return err })
	attempt("Set a pointer from a typed nil", func() any { slot(&p).Set(null); return p == nil })
	h.N = nil

	attempt("Set the same methods", func() any { slot(&also).Set(z); return also })
	attempt("Set an error", func() any { slot(&err).Set(e); return err })
	attempt("Set any", func() any { slot(&empty).Set(z); return empty })
	attempt("Set any from nil", func() any { slot(&empty).Set(null); return empty })
	attempt("Set Elem", func() any { slot(&s).Set(z.Elem()); return s })
	attempt("Set Elem of the type held", func() any { slot(&n).Set(z.Elem()); return n })
	attempt("Set an int from Elem", func() any { slot(&i).Set(a.Elem()); return i })
	attempt("Set ValueOf Interface", func() any { slot(&wide).Set(reflect.ValueOf(z.Interface())); return wide })

	convert := func(name string, v reflect.Value, t reflect.Type) {
		attempt(name, func() any {
			can := v.CanConvert(t)
			fmt.Print(can, " ")
			r := v.Convert(t)
			return fmt.Sprint(r.Type(), " ", r.Kind(), " ", r)
		})
	}
	convert("Convert to a wider interface", z, reflect.TypeFor[fmt.Stringer]())
	convert("Convert any to an interface", a, reflect.TypeFor[fmt.Stringer]())
	convert("Convert to the type held", z, reflect.TypeFor[number]())
	convert("Convert any to int", a, reflect.TypeFor[int]())
	convert("Convert any to int64", a, reflect.TypeFor[int64]())
	convert("Convert any to string", a, reflect.TypeFor[string]())
	convert("Convert a nil interface", null, reflect.TypeFor[fmt.Stringer]())
	convert("Convert a nil interface to a pointer", null, reflect.TypeFor[*failure]())
	convert("Convert to the same methods", z, reflect.TypeFor[alsoZeroer]())
	convert("Convert to any", z, reflect.TypeFor[any]())
	convert("Convert to itself", z, reflect.TypeFor[zeroer]())
	convert("Convert Elem", a.Elem(), reflect.TypeFor[int64]())

	attempt("Append", func() any { return reflect.Append(reflect.ValueOf([]fmt.Stringer{}), z).Len() })
	attempt("Append Elem", func() any { return reflect.Append(reflect.ValueOf([]fmt.Stringer{}), z.Elem()).Len() })

	byName, byKey, unmade := map[string]fmt.Stringer{}, map[fmt.Stringer]int{number{5}: 50}, map[fmt.Stringer]int(nil)
	key, one := reflect.ValueOf("k"), reflect.ValueOf(1)
	attempt("SetMapIndex an element", func() any { reflect.ValueOf(byName).SetMapIndex(key, z); return len(byName) })
	attempt("SetMapIndex a key", func() any { reflect.ValueOf(byKey).SetMapIndex(z, one); return len(byKey) })
	attempt("SetMapIndex a key of a nil map", func() any { reflect.ValueOf(unmade).SetMapIndex(z, one); return 0 })
	attempt("SetMapIndex deletes", func() any { reflect.ValueOf(byKey).SetMapIndex(z, reflect.Value{}); return len(byKey) })
	attempt("MapIndex", func() any { return reflect.ValueOf(byKey).MapIndex(z) })
	attempt("MapIndex Elem", func() any { return reflect.ValueOf(byKey).MapIndex(z.Elem()) })
	attempt("MapIndex an int from any", func() any { return reflect.ValueOf(map[int]string{6: "six"}).MapIndex(a) })
	attempt("MapIndex an int from Elem", func() any { return reflect.ValueOf(map[int]string{6: "six"}).MapIndex(a.Elem()) })

	show := reflect.ValueOf(func(s fmt.Stringer) string { return s.String() })
	shows := reflect.ValueOf(func(all ...fmt.Stringer) int { return len(all) })
	attempt("Call", func() any { return show.Call([]reflect.Value{z})[0] })
	attempt("Call Elem", func() any { return show.Call([]reflect.Value{z.Elem()})[0] })
	attempt("Call with an int from any", func() any {
		return reflect.ValueOf(func(i int) int { return i }).Call([]reflect.Value{a})[0]
	})
	attempt("Call variadic", func() any { return shows.Call([]reflect.Value{z.Elem(), z.Elem()})[0] })

	pipe := make(chan fmt.Stringer, 3)
	attempt("Send", func() any { reflect.ValueOf(pipe).Send(z); return len(pipe) })
	attempt("TrySend", func() any { return reflect.ValueOf(pipe).TrySend(z) })
	attempt("Send Elem", func() any { reflect.ValueOf(pipe).Send(z.Elem()); return len(pipe) })
	attempt("Select", func() any {
		chosen, _, _ := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectSend, Chan: reflect.ValueOf(pipe), Send: z}})
		return chosen
	})
	attempt("MakeFunc", func() any {
		f := reflect.MakeFunc(reflect.TypeFor[func() fmt.Stringer](), func([]reflect.Value) []reflect.Value { return []reflect.Value{z} })
		return f.Interface().(func() fmt.Stringer)()
	})
}
