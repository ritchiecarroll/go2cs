package main

import (
	"crypto"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

// reflect makes and fills values of a defined interface type that it reads from a program's own types: `type Any interface{}`
// as a struct field, `type Named Namer` over an interface with methods, one of another package, and a type parameter's.
// Every value that the type holds in Go goes in and comes out, and the type's method set is the interface's.

type Any interface{}

type Namer interface{ Name() string }

type Named Namer

type user struct{ N int }

func (u user) Name() string { return fmt.Sprint("user", u.N) }

type record struct {
	A Any
	R Named
	K crypto.PublicKey
	P interface{}
}

func typeOf[T any]() reflect.Type { return reflect.TypeFor[T]() }

func try(what string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(" ", what, "PANIC", r)
		}
	}()
	fmt.Println(" ", what, f())
}

func uses(t reflect.Type, x any) {
	v := reflect.ValueOf(x)
	try("asks", func() any {
		empty := reflect.TypeFor[any]()
		return fmt.Sprint(t.Kind(), t.NumMethod(), v.Type().AssignableTo(t), v.Type().Implements(t), v.CanConvert(t), t.Implements(t), t.AssignableTo(empty), empty.AssignableTo(t))
	})
	try("new", func() any {
		p, q := reflect.New(t).Elem(), reflect.New(t).Elem()
		p.Set(v)
		q.Set(p)
		p.Set(reflect.Zero(t))
		return fmt.Sprint(q, " ", q.Elem().Type(), " ", p.IsNil(), " ", p.Type() == t)
	})
	try("convert", func() any { w := v.Convert(t); return fmt.Sprint(w.Kind(), " ", w.Elem().Kind(), " ", w) })
	try("map", func() any {
		m := reflect.MakeMap(reflect.MapOf(t, t))
		m.SetMapIndex(v, v)
		return fmt.Sprint(m.Len(), " ", m.MapIndex(v), " ", m.MapKeys()[0])
	})
	try("slice", func() any {
		s := reflect.Append(reflect.MakeSlice(reflect.SliceOf(t), 1, 2), v)
		s.Index(0).Set(v)
		return s
	})
	try("array", func() any { a := reflect.New(reflect.ArrayOf(2, t)).Elem(); a.Index(1).Set(v); return a.Index(1) })
	try("chan", func() any {
		c := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, t), 1)
		c.Send(v)
		r, ok := c.Recv()
		return fmt.Sprint(r, " ", ok)
	})
	try("func", func() any {
		f := reflect.MakeFunc(reflect.FuncOf([]reflect.Type{t}, []reflect.Type{t}, false), func(a []reflect.Value) []reflect.Value { return a })
		return f.Call([]reflect.Value{v})[0]
	})
	try("struct", func() any {
		s := reflect.New(reflect.StructOf([]reflect.StructField{{Name: "F", Type: t, Tag: `k:"v"`}})).Elem()
		s.Field(0).Set(v)
		return fmt.Sprint(s, " ", s.Type().Field(0).Tag.Get("k"))
	})
}

func main() {
	rt := reflect.TypeFor[record]()
	for i := 0; i < rt.NumField(); i++ {
		fmt.Println(rt.Field(i).Name, rt.Field(i).Type, rt.Field(i).Type.Name())
		uses(rt.Field(i).Type, user{i})
	}
	fmt.Println("type parameter")
	uses(typeOf[Any](), 7)
	uses(typeOf[Named](), user{7})

	// What does not implement the interface stays refused.
	named := rt.Field(1).Type
	fmt.Println(reflect.TypeFor[int]().AssignableTo(named), reflect.TypeFor[int]().Implements(named), reflect.ValueOf(5).CanConvert(named), named.Method(0).Name)
	try("refused", func() any { reflect.New(named).Elem().Set(reflect.ValueOf(5)); return "stored" })

	// A type made from the field's type keeps the field's name in a struct.
	st := reflect.StructOf([]reflect.StructField{{Name: "A", Type: rt.Field(0).Type}})
	plain := reflect.StructOf([]reflect.StructField{{Name: "A", Type: rt.Field(3).Type}})
	fmt.Println(st, st == reflect.TypeOf(struct{ A Any }{}), plain, plain == reflect.TypeOf(struct{ A interface{} }{}), st == plain)

	// The decoder's step: a new value of each field's type, filled and stored.
	var r record
	dst := reflect.ValueOf(&r).Elem()
	for i := 0; i < dst.NumField(); i++ {
		n := reflect.New(rt.Field(i).Type).Elem()
		n.Set(reflect.ValueOf(user{10 + i}))
		dst.Field(i).Set(n)
	}
	fmt.Println(r.A, r.R.Name(), r.K, r.P)

	for i, v := range []reflect.Value{reflect.ValueOf(7), reflect.ValueOf(user{8})} {
		built(rt.Field(i).Type, v)
	}
	asserted(rt.Field(0).Type, rt.Field(1).Type)
	declared()
}

// built reads every type that reflect builds over t, and values of them. Each names t: []main.Any, and not []interface {}.
func built(t reflect.Type, v reflect.Value) {
	over := func(t reflect.Type) []reflect.Type {
		return []reflect.Type{
			reflect.SliceOf(t), reflect.SliceOf(reflect.SliceOf(t)), reflect.MapOf(reflect.TypeFor[string](), t), reflect.MapOf(t, reflect.TypeFor[int]()),
			reflect.ArrayOf(2, t), reflect.ChanOf(reflect.BothDir, t), reflect.FuncOf([]reflect.Type{t}, []reflect.Type{t}, false),
			reflect.PointerTo(t), reflect.PointerTo(reflect.SliceOf(t)), reflect.StructOf([]reflect.StructField{{Name: "G", Type: reflect.SliceOf(t)}}),
		}
	}
	types, again, plain := over(t), over(t), over(reflect.TypeFor[any]())
	fmt.Println("built over", t)
	for i, b := range types {
		fmt.Println(" ", b, b == again[i], b == plain[i], b.AssignableTo(plain[i]), plain[i].AssignableTo(b))
	}
	sliceT, mapT, keyT, arrayT, chanT, funcT, structT := types[0], types[2], types[3], types[4], types[5], types[6], types[9]
	fmt.Println(" ", sliceT.Elem() == t, types[1].Elem() == sliceT, mapT.Elem() == t, keyT.Key() == t, arrayT.Elem() == t, chanT.Elem() == t, funcT.In(0) == t, funcT.Out(0) == t, types[7].Elem() == t, structT.Field(0).Type == sliceT)

	slice := func() reflect.Value { s := reflect.MakeSlice(sliceT, 2, 3); s.Index(0).Set(v); return s }
	dict := func() reflect.Value { m := reflect.MakeMap(mapT); m.SetMapIndex(reflect.ValueOf("k"), v); return m }
	array := func() reflect.Value { a := reflect.New(arrayT).Elem(); a.Index(1).Set(v); return a }
	try("reads", func() any {
		s, m, a := slice(), dict(), array()
		return fmt.Sprint(s.Type(), s.Index(0).Type(), s.Slice(0, 1).Type(), s.Index(0).Addr().Type(), m.Type(), m.MapIndex(reflect.ValueOf("k")).Type(), a.Type(), a.Index(1).Type(), a.Slice(0, 1).Type())
	})
	try("appends", func() any {
		s := reflect.AppendSlice(reflect.Append(slice(), v), slice())
		p := reflect.New(sliceT)
		p.Elem().Set(s)
		p.Elem().Grow(4)
		return fmt.Sprint(s.Type(), s.Len(), s.Index(3), reflect.Copy(p.Elem(), slice()), p.Type(), p.Elem())
	})
	try("nested", func() any {
		s := reflect.MakeSlice(types[1], 1, 1)
		s.Index(0).Set(slice())
		w := reflect.New(structT).Elem()
		w.Field(0).Set(slice())
		return fmt.Sprint(s.Type(), s, w.Type(), w.Field(0).Type(), w)
	})
	try("ranges", func() any {
		it := dict().MapRange()
		it.Next()
		k := reflect.MakeMap(keyT)
		k.SetMapIndex(v, reflect.ValueOf(1))
		return fmt.Sprint(it.Value().Type(), it.Value(), k.MapKeys()[0].Type(), k.MapIndex(v))
	})
	try("calls", func() any {
		f := reflect.MakeFunc(funcT, func(a []reflect.Value) []reflect.Value { return a })
		o := f.Call([]reflect.Value{v})[0]
		c := reflect.MakeChan(chanT, 1)
		c.Send(v)
		_, got, ok := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: c}})
		return fmt.Sprint(f.Type(), o.Type(), o, c.Type(), got.Type(), got, ok)
	})

	// In an interface, a value keeps the type: %T, TypeOf, ==, a map key, and back into reflect.
	try("holds", func() any {
		var x any
		reflect.ValueOf(&x).Elem().Set(slice())
		w := reflect.ValueOf(x)
		w.Index(1).Set(v)
		return fmt.Sprintf("%T %T %T %T %v %v %v", x, dict().Interface(), array().Interface(), reflect.New(t).Interface(), reflect.TypeOf(x) == sliceT, w.Type() == sliceT, x)
	})
	try("equal", func() any {
		a, p := array().Interface(), reflect.New(sliceT)
		m := map[any]int{a: 1}
		return fmt.Sprint(a == array().Interface(), a == any(1), m[array().Interface()], p.Interface() == p.Interface(), p.Elem().Addr().Interface() == p.Interface(), p.Interface() == reflect.New(sliceT).Interface(),
			reflect.DeepEqual(slice().Interface(), slice().Interface()), reflect.DeepEqual(slice().Interface(), []Other{v.Interface(), nil}))
	})
	try("unequal", func() any { x := slice().Interface(); return x == x })
	try("unhashed", func() any { return map[any]int{slice().Interface(): 1} })
	try("json", func() any {
		j, err := json.Marshal([]any{slice().Interface(), dict().Interface(), array().Interface()})
		return fmt.Sprint(string(j), err)
	})
	try("not an int", func() any { return slice().Interface().(int) })
	try("switch", func() any {
		switch slice().Interface().(type) {
		case int, []any, map[string]any:
			return "plain"
		case fmt.Stringer:
			return "Stringer"
		}
		return "none"
	})

	// What Go refuses, it refuses by the type's name.
	odd := reflect.ValueOf([]any{1})
	try("set", func() any { reflect.New(sliceT).Elem().Set(odd); return "stored" })
	try("set back", func() any { reflect.ValueOf(new([]any)).Elem().Set(slice()); return "stored" })
	try("convert", func() any { return slice().Convert(odd.Type()) })
	try("call", func() any { return reflect.ValueOf(func([]any) {}).Call([]reflect.Value{slice()}) })
	if t.NumMethod() > 0 {
		try("wrong element", func() any { slice().Index(0).Set(odd); return "stored" })
		try("wrong entry", func() any { dict().SetMapIndex(reflect.ValueOf("k"), odd); return "stored" })
		try("wrong append", func() any { return reflect.Append(slice(), odd) })
		try("wrong send", func() any { reflect.MakeChan(chanT, 1).Send(odd); return "sent" })
	}
}

type Other interface{}

func is[T any](x any) bool { _, ok := x.(T); return ok }

func isSlice[T any](x any) bool { _, ok := x.([]T); return ok }

func inSwitch[T any](x any) bool {
	switch x.(type) {
	case []T:
		return true
	}
	return false
}

// asserted asks for the type itself. []Any and []any are one C# type, so the converted program states which one it asks for.
// It cannot where a type parameter is one or the other, nor for a channel: there it has to refuse by name, and never to
// give the other one's answer.
func asserted(t, named reflect.Type) {
	ask := func(what string, want bool, f func() bool) {
		try(what, func() any { return f() })
	}
	undecided := func(what string, want bool, f func() bool) {
		defer func() {
			if r := recover(); r != nil && !strings.Contains(fmt.Sprint(r), "does not tell the two apart") {
				fmt.Println(" ", what, "PANIC", r)
			}
		}()
		if got := f(); got != want {
			fmt.Println(" ", what, "answers", got)
		}
	}
	s, m := reflect.MakeSlice(reflect.SliceOf(t), 1, 1), reflect.MakeMap(reflect.MapOf(reflect.TypeFor[string](), t))
	a, c := reflect.New(reflect.ArrayOf(2, t)).Elem(), reflect.MakeChan(reflect.ChanOf(reflect.BothDir, t), 1)
	f := reflect.Zero(reflect.FuncOf([]reflect.Type{t}, nil, false))
	ask("[]any", false, func() bool { _, ok := s.Interface().([]any); return ok })
	ask("[]Any", true, func() bool { _, ok := s.Interface().([]Any); return ok })
	undecided("TypeAssert", false, func() bool { _, ok := reflect.TypeAssert[[]any](s); return ok })
	ask("map any", false, func() bool { _, ok := m.Interface().(map[string]any); return ok })
	ask("map Any", true, func() bool { _, ok := m.Interface().(map[string]Any); return ok })
	ask("[2]any", false, func() bool { _, ok := a.Interface().([2]any); return ok })
	ask("[2]Any", true, func() bool { _, ok := a.Interface().([2]Any); return ok })
	ask("[3]Any", false, func() bool { _, ok := a.Interface().([3]Any); return ok })
	undecided("chan any", false, func() bool { _, ok := c.Interface().(chan any); return ok })
	ask("chan Any", true, func() bool { _, ok := c.Interface().(chan Any); return ok })
	ask("func any", false, func() bool { _, ok := f.Interface().(func(any)); return ok })
	ask("func Any", true, func() bool { _, ok := f.Interface().(func(Any)); return ok })
	ask("*any", false, func() bool { _, ok := reflect.New(t).Interface().(*any); return ok })
	ask("*Any", true, func() bool { _, ok := reflect.New(t).Interface().(*Any); return ok })
	ask("*[]any", false, func() bool { _, ok := reflect.New(s.Type()).Interface().(*[]any); return ok })
	ask("[]Namer", false, func() bool { _, ok := reflect.Zero(reflect.SliceOf(named)).Interface().([]Namer); return ok })
	undecided("== []any", false, func() bool { return a.Interface() == any([2]any{}) })
	ask("[]Other", false, func() bool { _, ok := s.Interface().([]Other); return ok })
	ask("*[2]any", false, func() bool { _, ok := reflect.New(a.Type()).Interface().(*[2]any); return ok })
	ask("*[2]Any", true, func() bool { _, ok := reflect.New(a.Type()).Interface().(*[2]Any); return ok })
	ask("must any", false, func() bool { return s.Interface().([]any) == nil })
	ask("must Other", false, func() bool { return s.Interface().([]Other) == nil })
	ask("must func", false, func() bool { return f.Interface().(func(any)) == nil })
	ask("must Any", true, func() bool { return len(s.Interface().([]Any)) == 1 })
	sized := reflect.MakeFunc(reflect.FuncOf([]reflect.Type{a.Type()}, nil, false), func([]reflect.Value) []reflect.Value { return nil })
	ask("func [2]any", false, func() bool { _, ok := sized.Interface().(func([2]any)); return ok })
	ask("func [2]Any", true, func() bool { _, ok := sized.Interface().(func([2]Any)); return ok })
	undecided("generic any", false, func() bool { return is[[]any](s.Interface()) })
	undecided("generic Any", true, func() bool { return is[[]Any](s.Interface()) })
	undecided("generic func", false, func() bool { return is[func(any)](f.Interface()) })
	undecided("generic slice", false, func() bool { return isSlice[any](s.Interface()) })
	undecided("generic switch", false, func() bool { return inSwitch[any](s.Interface()) })
	ask("generic int", false, func() bool {
		return is[int](s.Interface()) || isSlice[int](s.Interface()) || inSwitch[int](s.Interface())
	})
	ask("switch both", true, func() bool {
		switch s.Interface().(type) {
		case []any, []Other:
			return false
		case []Any:
			return true
		}
		return false
	})
	ask("switch", true, func() bool {
		switch x := s.Interface().(type) {
		case int:
			return x == 0
		case []Any:
			return len(x) == 1
		}
		return false
	})
	ask("switch map", true, func() bool {
		switch m.Interface().(type) {
		case int, map[string]Any:
			return true
		}
		return false
	})
	ask("switch array", true, func() bool {
		switch x := a.Interface().(type) {
		case [3]Any:
			return false
		case [2]Any:
			return x[0] == nil
		}
		return false
	})
	ask("switch chan", true, func() bool {
		switch c.Interface().(type) {
		case <-chan Any:
			return false
		case chan Any:
			return true
		}
		return false
	})
}

// declared asserts values of types that the program writes itself. Nothing is refused.
func declared() {
	kinds := ""
	for _, x := range []any{[]Any{1}, map[string]Any{"k": 1}, [2]Any{}, make(chan Any), make(<-chan Any), new(Any), []Named{nil, nil}, 1} {
		switch y := x.(type) {
		case int:
			kinds += fmt.Sprint("int ", y)
		case []Any:
			kinds += fmt.Sprint("slice ", len(y), " ")
		case []Named:
			kinds += fmt.Sprint("named ", len(y), " ")
		case map[string]Any, *Any:
			kinds += "map or pointer "
		case [2]Any:
			kinds += fmt.Sprint("array ", len(y), " ")
		case <-chan Any:
			kinds += fmt.Sprint("receive ", y == nil, " ")
		case chan Any:
			kinds += fmt.Sprint("chan ", y == nil, " ")
		}
	}
	_, ok := any([]Any{1}).([]Any)
	_, ok2 := any(map[string]Any{}).(map[string]Any)
	fmt.Println(kinds, ok, ok2)
}
