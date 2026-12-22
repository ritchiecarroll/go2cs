// AnonTypeInsideAssertion guards an anonymous struct or interface written INSIDE the type of an assertion, a type-switch
// case or a type argument: `v.([]struct{ N int })`, `case map[string]interface{ Name() string }:`. Nothing lifted such a
// literal to a C# type, so the converter refused the program. The lift must also be the one the value was made with, or
// the assertion would answer false: the functions that make the values are in zmakers.go, visited after this file, and
// some are exported or are variables, which need a public C# type.
package main

import "fmt"

type box[T any] struct{ v T }

func id[T any](v T) T { return v }

func get[T any](v any) (T, bool) {
	t, ok := v.(T)
	return t, ok
}

func ask(name string, v any) {
	if s, ok := v.([]struct{ N int }); ok {
		fmt.Println(name, "slice", s, len(s), s[0].N)
	}
	if m, ok := v.(map[string]struct{ N int }); ok {
		fmt.Println(name, "map", m, m["a"].N)
	}
	if m, ok := v.(map[struct{ K string }]struct{ N int }); ok {
		fmt.Println(name, "key and value", m, m[struct{ K string }{"a"}].N)
	}
	if p, ok := v.([]*struct{ N int }); ok {
		fmt.Println(name, "slice of pointers", p[0].N)
	}
	if p, ok := v.(*[]struct{ N int }); ok {
		fmt.Println(name, "pointer to slice", (*p)[0].N)
	}
	if a, ok := v.([2]struct{ N int }); ok {
		fmt.Println(name, "array", a, a[1].N)
	}
	if c, ok := v.(chan struct{ N int }); ok {
		fmt.Println(name, "chan", (<-c).N)
	}
	if f, ok := v.(func(struct{ N int }) struct{ M string }); ok {
		fmt.Println(name, "func", f(struct{ N int }{4}).M)
	}
	if b, ok := v.(box[[]struct{ N int }]); ok {
		fmt.Println(name, "type argument", b.v)
	}
	if d, ok := v.(map[string][]struct{ L []struct{ Q int } }); ok {
		fmt.Println(name, "nested", d, d["a"][0].L[0].Q)
	}
	if i, ok := v.([]interface{ Name() string }); ok {
		fmt.Println(name, "interfaces", i[0].Name())
	}
	// Types that differ from a maker's in one part only.
	if t, ok := v.([]struct {
		N int `json:"n"`
	}); ok {
		fmt.Println(name, "tagged", t)
	}
	if t, ok := v.([]struct{ N int64 }); ok {
		fmt.Println(name, "int64", t)
	}
}

func classify(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case []struct{ N int }:
		return fmt.Sprint("slice ", len(x), x[0].N)
	case map[string]struct{ N int }, map[struct{ K string }]struct{ N int }:
		return fmt.Sprintf("maps %v", x)
	case ([]*struct{ N int }):
		x[0].N++
		return fmt.Sprint("pointers ", x[0].N)
	case []interface{ Name() string }:
		return "interfaces " + x[0].Name()
	case map[string]interface{ Name() string }:
		return "interface map " + x["a"].Name()
	case func(struct{ N int }) struct{ M string }:
		return "func " + x(struct{ N int }{5}).M
	}
	return "other"
}

func main() {
	for _, x := range []struct {
		name string
		v    any
	}{
		{"local", makeSlice()}, {"exported", MakeSlice()}, {"typed", makeTyped()}, {"exported typed", MakeTyped()},
		{"var", rows}, {"exported var", Rows}, {"method", maker{}.rows()}, {"appended", makeAppended()},
		{"closure", func() any { return []struct{ N int }{{77}} }()},
		{"map", makeMap()}, {"both", makeBoth()}, {"pointers", makePointers()}, {"pointer", makePointer()},
		{"array", makeArray()}, {"chan", makeChan()}, {"func", makeFunc()}, {"box", makeBox()}, {"nested", makeNested()},
		{"interfaces", makeInterfaces()}, {"interface map", makeInterfaceMap()},
		{"tagged", makeTagged()}, {"int64", makeInt64()}, {"named", makeNamed()}, {"nil", nil},
	} {
		ask(x.name, x.v)
		fmt.Println(x.name, "is", classify(x.v))
	}

	// A type argument, explicit in a call, an uncalled instantiation, a variable's type and a literal's.
	a, ok := get[[]struct{ N int }](makeSlice())
	fmt.Println(a, ok)
	b, ok := get[map[string]interface{ Name() string }](makeInterfaceMap())
	fmt.Println(b["a"].Name(), ok)
	c, ok := get[map[struct{ K string }]struct{ N int }](makeBoth())
	fmt.Println(c, ok)
	name := id[[]interface{ Name() string }]
	fmt.Println(name(makeInterfaces().([]interface{ Name() string }))[0].Name())
	lit := box[[]interface{ Name() string }]{[]interface{ Name() string }{label("z")}}
	var zero box[map[string]interface{ Name() string }]
	fmt.Println(lit.v[0].Name(), zero.v == nil)

	// The types inside the fields of a struct literal that is asserted itself.
	cases, ok := makeTable().(struct {
		Name  string
		Cases []struct{ In, Out int }
	})
	fmt.Println(cases, ok, cases.Cases[1].Out)
	node, ok := makeNode().(struct {
		N    int
		Next *struct{ P int }
	})
	fmt.Println(node.N, node.Next.P, ok)
	both, ok := any(MakeTable()).(struct {
		Name  string
		Cases []struct{ In, Out int }
	})
	fmt.Println(both, ok, Table.Cases[0].In)

	// The failure names both types.
	func() {
		defer func() { fmt.Println(recover()) }()
		fmt.Println(makeSlice().([]struct{ M int }))
	}()

	// The asserted value shares its elements with the one that was made.
	s := rows
	t := any(s).([]struct{ N int })
	t[0].N = 100
	t = append(t, struct{ N int }{8})
	fmt.Println(rows, t)
}
