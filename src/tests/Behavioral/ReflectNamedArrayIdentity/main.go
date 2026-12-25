package main

// Every route to one Go type must answer one reflect.Type. A container of a NAMED array
// (quad) once carried quad's own length as dims cargo on some routes and not on others,
// so TypeOf, the builders, typed nil and TypeFor interned two descriptors for one type.

import (
	"fmt"
	"reflect"
)

type quad [4]int

type M [2]quad

type pair[T any] [2]T

type route struct {
	name string
	t    func() reflect.Type
}

func cell(f func() string) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = "PANIC"
		}
	}()
	return f()
}

func elemLen(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Array, reflect.Slice, reflect.Pointer, reflect.Chan, reflect.Map:
		e := t.Elem()
		if e.Kind() == reflect.Array {
			return fmt.Sprint(e.Len())
		}
		if e.Kind() == reflect.Array || e.Kind() == reflect.Slice {
			return "-"
		}
		return "-"
	case reflect.Struct:
		return fmt.Sprint(t.Field(0).Type.Len())
	case reflect.Func:
		e := t.In(0).Elem()
		return fmt.Sprint(e.Len())
	}
	return "-"
}

func deep(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Array:
		if t.Elem().Kind() == reflect.Array && t.Elem().Elem().Kind() == reflect.Array {
			return fmt.Sprint(t.Elem().Elem().Len())
		}
	case reflect.Slice, reflect.Pointer, reflect.Chan:
		if t.Elem().Kind() == reflect.Slice || t.Elem().Kind() == reflect.Array && t.Elem().Elem().Kind() == reflect.Array {
			return fmt.Sprint(t.Elem().Elem().Len())
		}
	case reflect.Map:
		if t.Key().Kind() == reflect.Array {
			return fmt.Sprint(t.Key().Elem().Len())
		}
	case reflect.Struct:
		return fmt.Sprint(t.Field(0).Type.Elem().Len())
	}
	return "-"
}

func show(shape string, rs []route) {
	base := rs[0].t()
	for _, r := range rs {
		t := r.t()
		fmt.Printf("%-16s %-9s", shape, r.name)
		fmt.Printf(" str=%s", cell(func() string { return t.String() }))
		fmt.Printf(" size=%s", cell(func() string { return fmt.Sprint(t.Size()) }))
		fmt.Printf(" align=%s", cell(func() string { return fmt.Sprint(t.Align()) }))
		fmt.Printf(" len=%s", cell(func() string {
			if t.Kind() == reflect.Array {
				return fmt.Sprint(t.Len())
			}
			return "-"
		}))
		fmt.Printf(" elen=%s", cell(func() string { return elemLen(t) }))
		fmt.Printf(" deep=%s", cell(func() string { return deep(t) }))
		fmt.Printf(" cmp=%s", cell(func() string { return fmt.Sprint(t.Comparable()) }))
		fmt.Printf(" zero=%s", cell(func() string {
			return fmt.Sprint(reflect.DeepEqual(reflect.Zero(t).Interface(), reflect.New(t).Elem().Interface()))
		}))
		fmt.Printf(" eq=%s\n", cell(func() string { return fmt.Sprint(t == base) }))
	}
}

func main() {
	q := reflect.TypeFor[quad]()
	show("[2]quad", []route{
		{"TypeOf", func() reflect.Type { return reflect.TypeOf([2]quad{}) }},
		{"ptrElem", func() reflect.Type { return reflect.TypeOf((*[2]quad)(nil)).Elem() }},
		{"ArrayOf", func() reflect.Type { return reflect.ArrayOf(2, q) }},
	})
	show("[]quad", []route{
		{"TypeFor", func() reflect.Type { return reflect.TypeFor[[]quad]() }},
		{"TypeOf", func() reflect.Type { return reflect.TypeOf([]quad{{1}}) }},
		{"typednil", func() reflect.Type { return reflect.TypeOf(([]quad)(nil)) }},
		{"SliceOf", func() reflect.Type { return reflect.SliceOf(q) }},
	})
	show("*quad", []route{
		{"TypeFor", func() reflect.Type { return reflect.TypeFor[*quad]() }},
		{"TypeOf", func() reflect.Type { return reflect.TypeOf(&quad{}) }},
		{"typednil", func() reflect.Type { return reflect.TypeOf((*quad)(nil)) }},
		{"PtrTo", func() reflect.Type { return reflect.PointerTo(q) }},
	})
	show("map[[2]quad]int", []route{
		{"TypeOf", func() reflect.Type { return reflect.TypeOf(map[[2]quad]int{{}: 1}) }},
		{"MapOf", func() reflect.Type { return reflect.MapOf(reflect.ArrayOf(2, q), reflect.TypeFor[int]()) }},
	})
	show("map[string]quad", []route{
		{"TypeFor", func() reflect.Type { return reflect.TypeFor[map[string]quad]() }},
		{"TypeOf", func() reflect.Type { return reflect.TypeOf(map[string]quad{"a": {}}) }},
		{"typednil", func() reflect.Type { return reflect.TypeOf((map[string]quad)(nil)) }},
		{"MapOf", func() reflect.Type { return reflect.MapOf(reflect.TypeFor[string](), q) }},
	})
	show("chan quad", []route{
		{"TypeFor", func() reflect.Type { return reflect.TypeFor[chan quad]() }},
		{"TypeOf", func() reflect.Type { return reflect.TypeOf(make(chan quad)) }},
		{"typednil", func() reflect.Type { return reflect.TypeOf((chan quad)(nil)) }},
		{"ChanOf", func() reflect.Type { return reflect.ChanOf(reflect.BothDir, q) }},
	})
	show("[][]quad", []route{
		{"TypeFor", func() reflect.Type { return reflect.TypeFor[[][]quad]() }},
		{"TypeOf", func() reflect.Type { return reflect.TypeOf([][]quad{{{1}}}) }},
		{"typednil", func() reflect.Type { return reflect.TypeOf(([][]quad)(nil)) }},
		{"SliceOf2", func() reflect.Type { return reflect.SliceOf(reflect.SliceOf(q)) }},
	})
	// StructOf answers the program's own struct{ F [2]quad }, as Go's does for a type already in
	// the binary.
	show("struct{f [2]quad}", []route{
		{"TypeFor", func() reflect.Type { return reflect.TypeFor[struct{ F [2]quad }]() }},
		{"TypeOf", func() reflect.Type { return reflect.TypeOf(struct{ F [2]quad }{}) }},
		{"StructOf", func() reflect.Type {
			return reflect.StructOf([]reflect.StructField{{Name: "F", Type: reflect.ArrayOf(2, q)}})
		}},
	})
	show("func([]quad)", []route{
		{"TypeFor", func() reflect.Type { return reflect.TypeFor[func([]quad)]() }},
		{"TypeOf", func() reflect.Type { return reflect.TypeOf(func([]quad) {}) }},
		{"typednil", func() reflect.Type { return reflect.TypeOf((func([]quad))(nil)) }},
		{"FuncOf", func() reflect.Type {
			return reflect.FuncOf([]reflect.Type{reflect.SliceOf(q)}, nil, false)
		}},
	})
	show("M", []route{
		{"TypeFor", func() reflect.Type { return reflect.TypeFor[M]() }},
		{"TypeOf", func() reflect.Type { return reflect.TypeOf(M{}) }},
		{"ptrElem", func() reflect.Type { return reflect.TypeOf((*M)(nil)).Elem() }},
	})
	show("[]M", []route{
		{"TypeFor", func() reflect.Type { return reflect.TypeFor[[]M]() }},
		{"TypeOf", func() reflect.Type { return reflect.TypeOf([]M{{}}) }},
		{"typednil", func() reflect.Type { return reflect.TypeOf(([]M)(nil)) }},
		{"SliceOf", func() reflect.Type { return reflect.SliceOf(reflect.TypeFor[M]()) }},
	})

	p := reflect.TypeFor[pair[int32]]()
	show("[]pair[int32]", []route{
		{"TypeFor", func() reflect.Type { return reflect.TypeFor[[]pair[int32]]() }},
		{"TypeOf", func() reflect.Type { return reflect.TypeOf([]pair[int32]{{1, 2}}) }},
		{"typednil", func() reflect.Type { return reflect.TypeOf(([]pair[int32])(nil)) }},
		{"SliceOf", func() reflect.Type { return reflect.SliceOf(p) }},
	})
	show("[2]pair[int32]", []route{
		{"TypeOf", func() reflect.Type { return reflect.TypeOf([2]pair[int32]{}) }},
		{"ptrElem", func() reflect.Type { return reflect.TypeOf((*[2]pair[int32])(nil)).Elem() }},
		{"ArrayOf", func() reflect.Type { return reflect.ArrayOf(2, p) }},
	})

	// Value.Set and Convert across routes, no reflect.Type named by the caller.
	var dst []quad
	fmt.Println("set:", cell(func() string {
		reflect.ValueOf(&dst).Elem().Set(reflect.MakeSlice(reflect.SliceOf(q), 1, 1))
		return fmt.Sprint(len(dst), len(dst[0]))
	}))
	fmt.Println("convert:", cell(func() string {
		v := reflect.MakeSlice(reflect.SliceOf(q), 2, 2).Convert(reflect.TypeOf(dst))
		return fmt.Sprint(v.Len(), v.Type() == reflect.TypeOf(dst))
	}))
	fmt.Println("assignable:", cell(func() string {
		return fmt.Sprint(reflect.SliceOf(q).AssignableTo(reflect.TypeOf(dst)))
	}))
	var ifc any = []quad{{1, 2, 3, 4}}
	fmt.Println("iface:", cell(func() string {
		return fmt.Sprint(reflect.TypeOf(ifc) == reflect.SliceOf(q), reflect.TypeOf(ifc) == reflect.TypeFor[[]quad]())
	}))

	// A value StructOf builds is a value of the program's type, so it asserts to it; the second
	// line is reflect's TestStructOfAnonymous shape, a field copied from the program's own
	// struct with an embedded field.
	fmt.Println("structof:", cell(func() string {
		st := reflect.StructOf([]reflect.StructField{{Name: "F", Type: reflect.ArrayOf(2, q)}})
		_, ok := reflect.New(st).Elem().Interface().(struct{ F [2]quad })
		return fmt.Sprint(st == reflect.TypeOf(struct{ F [2]quad }{}), ok)
	}))
	fmt.Println("structof embed:", cell(func() string {
		var s any = struct{ M }{}
		st := reflect.StructOf([]reflect.StructField{reflect.TypeOf(s).Field(0)})
		_, ok := reflect.New(st).Elem().Interface().(struct{ M })
		return fmt.Sprint(st == reflect.TypeOf(s), ok)
	}))

	overNamed()
}

// a type over another named array has that array's length, wherever it is an element
type (
	Triple [3]int
	Vec    Triple
	Pairs  [][2]Vec
	ByName map[string][2]Vec
	Two    [2]Vec
	Fields struct {
		S []Vec
		V Vec
		M map[Vec]Vec
	}
)

func overNamed() {
	line := func(name string, f func() any) {
		fmt.Println(name+":", cell(func() string { return fmt.Sprintf("%v", f()) }))
	}
	line("empty", func() any { return reflect.TypeOf(Pairs{}) })
	line("literal", func() any { return fmt.Sprintf("%#v", Pairs{{{1}}}) })
	line("map literal", func() any { return fmt.Sprintf("%#v", ByName{"a": {{1}}}) })
	line("array", func() any { return fmt.Sprintf("%#v %#v", Two{{1}}, [][2]Vec{{{1}}}) })
	line("len", func() any {
		return []int{reflect.TypeFor[Vec]().Len(), reflect.TypeFor[Two]().Elem().Len(), reflect.TypeOf([]Vec{}).Elem().Len()}
	})
	line("size", func() any { return []uintptr{reflect.TypeFor[Vec]().Size() / 3, reflect.TypeFor[Two]().Size() / 6} })
	line("zero", func() any { return fmt.Sprintf("%#v", reflect.Zero(reflect.TypeFor[Vec]())) })
	line("new", func() any { return fmt.Sprintf("%#v", reflect.New(reflect.TypeFor[Vec]()).Elem()) })
	line("key", func() any {
		t := reflect.TypeFor[Fields]()
		return []int{t.Field(2).Type.Key().Len(), t.Field(2).Type.Elem().Len(), t.Field(0).Type.Elem().Len()}
	})
	line("same", func() any {
		return []bool{reflect.TypeOf([]Vec{}) == reflect.TypeFor[[]Vec](), reflect.TypeOf(map[int]Vec{}) == reflect.TypeFor[map[int]Vec]()}
	})
}
