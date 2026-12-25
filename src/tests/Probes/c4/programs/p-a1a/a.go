package main

import "fmt"

type box[T any] struct{ v T }

func id[T any](v T) T { return v }
func get[T any](v any) (T, bool) {
	t, ok := v.(T)
	return t, ok
}

// asserters come before every maker
func ask(name string, v any) {
	if s, ok := v.([]struct{ N int }); ok {
		fmt.Println(name, "slice", s, len(s), s[0].N)
	}
	if m, ok := v.(map[string]struct{ N int }); ok {
		fmt.Println(name, "map", m, m["a"].N)
	}
	if m, ok := v.(map[struct{ K string }]struct{ N int }); ok {
		fmt.Println(name, "both", m, m[struct{ K string }{"a"}].N)
	}
	if p, ok := v.([]*struct{ N int }); ok {
		fmt.Println(name, "ptrs", p[0].N)
	}
	if p, ok := v.(*[]struct{ N int }); ok {
		fmt.Println(name, "ptr", (*p)[0].N)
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
	if b, ok := v.(box[struct{ N int }]); ok {
		fmt.Println(name, "box", b.v.N)
	}
	if b, ok := v.(box[[]struct{ N int }]); ok {
		fmt.Println(name, "boxslice", b.v)
	}
	if d, ok := v.(map[string][]struct{ L []struct{ Q int } }); ok {
		fmt.Println(name, "deep", d, d["a"][0].L[0].Q)
	}
	if i, ok := v.([]interface{ Name() string }); ok {
		fmt.Println(name, "ifaces", i[0].Name())
	}
	if i, ok := v.(map[string]interface{ Name() string }); ok {
		fmt.Println(name, "ifacemap", i["a"].Name())
	}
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
	case []*struct{ N int }:
		x[0].N++
		return fmt.Sprint("ptrs ", x[0].N)
	case *[]struct{ N int }:
		return fmt.Sprint("ptr ", (*x)[0])
	case [2]struct{ N int }:
		return fmt.Sprint("array ", x)
	case chan struct{ N int }:
		return fmt.Sprint("chan ", cap(x))
	case box[struct{ N int }]:
		return fmt.Sprint("box ", x.v.N)
	case []interface{ Name() string }:
		return "ifaces " + x[0].Name()
	case map[string]interface{ Name() string }:
		return "ifacemap " + x["a"].Name()
	case func(struct{ N int }) struct{ M string }:
		return "func " + x(struct{ N int }{5}).M
	default:
		return "other"
	}
}

var early, earlyOK = any(make2()).([]struct{ N int })

func main() {
	vals := []struct {
		name string
		v    any
	}{
		{"local", mkSlice()}, {"exported", MkSlice()}, {"exportedTyped", MkTyped()}, {"typed", mkTyped()},
		{"var", data}, {"Var", Data}, {"varTyped", dataTyped}, {"VarTyped", DataTyped},
		{"field", holder{}.with().items}, {"Field", Holder{}.With().Items},
		{"map", mkMap()}, {"both", mkBoth()}, {"ptrs", mkPtrs()}, {"ptr", mkPtr()}, {"array", mkArray()},
		{"chan", mkChan()}, {"func", mkFunc()}, {"box", mkBox()}, {"boxslice", mkBoxSlice()}, {"deep", mkDeep()},
		{"ifaces", mkIfaces()}, {"ifacemap", mkIfaceMap()}, {"tagged", mkTagged()}, {"int64", mk64()}, {"named", mkNamed()},
		{"nil", nil}, {"closure", func() any { return []struct{ N int }{{77}} }()}, {"method", holder{}.make()},
		{"append", mkAppend()}, {"other", 5}, {"file", other()}, {"Other", Other()},
	}
	for _, x := range vals {
		ask(x.name, x.v)
		fmt.Println(x.name, classify(x.v))
	}
	fmt.Println(early, earlyOK)
	a, ok := get[[]struct{ N int }](mkSlice())
	fmt.Println(a, ok)
	b, ok := get[map[string]interface{ Name() string }](mkIfaceMap())
	fmt.Println(b["a"].Name(), ok)
	c, ok := get[map[struct{ K string }]struct{ N int }](mkBoth())
	fmt.Println(c, ok)
	fmt.Println(id[[]interface{ Name() string }](nil) == nil, len(id[map[struct{ K string }]struct{ N int }](mkBoth().(map[struct{ K string }]struct{ N int }))))
	bi := box[[]interface{ Name() string }]{[]interface{ Name() string }{n1("z")}}
	fmt.Println(bi.v[0].Name())
	var bv box[map[string]interface{ Name() string }]
	fmt.Println(bv.v == nil)
	fv := id[[]interface{ Name() string }]
	fmt.Println(fv(bi.v)[0].Name())
	func() {
		defer func() { fmt.Println(recover()) }()
		fmt.Println(mkSlice().([]struct{ M int }))
	}()
	func() {
		defer func() { fmt.Println(recover()) }()
		fmt.Println(mkSlice().(map[string]interface{ Name() string }))
	}()
	s := mkSlice().([]struct{ N int })
	s = append(s, struct{ N int }{8})
	s[0].N = 100
	var t []struct{ N int } = s
	fmt.Println(s, t, len(s))
	for _, e := range mkSlice().([]struct{ N int }) {
		fmt.Print(e.N, " ")
	}
	fmt.Println()
}
