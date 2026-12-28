package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"

	"SliceOfDefinedInterface/lib"
)

type Any interface{}
type Str interface{ String() string }
type Named []Any

type Holder struct {
	A []Any
	M map[string]Any
	S []Str
}

// Else is a second name for the same type. One without a name can be either (row TypesOfGenericCode).
type Else interface{}

func gen[T any](v T) any   { return v }
func is[T any](v any) bool { _, ok := v.(T); return ok }
func name[T any]() string  { return reflect.TypeFor[T]().String() }
func kind(v any) string {
	switch v.(type) {
	case []any:
		return "[]any"
	case []Any:
		return "[]Any"
	case map[string]any:
		return "map any"
	case map[string]Any:
		return "map Any"
	case func(any):
		return "func any"
	case func(Any):
		return "func Any"
	case *[]any:
		return "*[]any"
	case *[]Any:
		return "*[]Any"
	case [2]any:
		return "[2]any"
	case [2]Any:
		return "[2]Any"
	case nil:
		return "nil"
	}
	return "other"
}

func try(n string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(n, "panic:", e)
		}
	}()
	f()
}

func main() {
	a := []Any{1, "x"}
	m := map[string]Any{"k": 1}
	f := func(Any) {}
	var np *[]Any
	var nf func(Any)
	fmt.Printf("%T %T %T %T %T %T %T\n", a, m, f, &a, np, nf, [2]Any{})
	fmt.Println(kind(a), kind(m), kind(f), kind(&a), kind(np), kind(nf), kind([2]Any{}))
	fmt.Println(kind([]any{1}), kind(map[string]any{}), kind(func(any) {}), kind(&[]any{}), kind([2]any{}), kind(nil))
	fmt.Println(a, m, fmt.Sprint([]any{a[0]}...), len(a))
	fmt.Printf("%v %+v %#v\n", a, m, a)
	var x any = a
	_, ok1 := x.([]Any)
	_, ok2 := x.([]any)
	fmt.Println(ok1, ok2)
	try("assert", func() { _ = x.([]any) })
	x.([]Any)[0] = 7
	fmt.Println(a[0])
	fmt.Println(any([2]Any{1, 2}) == any([2]Any{1, 2}), any(np) == any((*[]Any)(nil)))
	fmt.Println(reflect.DeepEqual(a, []Any{7, "x"}), reflect.DeepEqual(any(a), a))
	set := map[any]int{[1]Any{1}: 1, [1]Any{2}: 2}
	fmt.Println(len(set), set[[1]Any{1}], set[[1]Any{2}])
	b, err := json.Marshal(a)
	fmt.Println(string(b), err)
	b, _ = json.Marshal(m)
	fmt.Println(string(b))
	var back []Any
	fmt.Println(json.Unmarshal([]byte(`[1,{"a":2}]`), &back), back)
	sort.Slice(a, func(i, j int) bool { return fmt.Sprint([]any{a[0]}...) > fmt.Sprint(a[j]) })
	fmt.Println(a)
	h := Holder{A: a, M: m}
	t := reflect.TypeOf(h)
	for i := 0; i < t.NumField(); i++ {
		fmt.Println(t.Field(i).Name, t.Field(i).Type, reflect.ValueOf(h).Field(i).Type(), reflect.ValueOf(h).Field(i).Kind())
	}
	fv := reflect.ValueOf(h).Field(0).Interface()
	_, ok1 = fv.([]Any)
	_, ok2 = fv.([]any)
	fmt.Println(ok1, ok2, fv)
	fmt.Println(reflect.ValueOf(a).Index(0).Type(), reflect.ValueOf(a).Index(0).Kind(), reflect.TypeOf(a).Elem(), reflect.TypeOf(a).Elem().Name())
	rv := reflect.Append(reflect.ValueOf(a), reflect.ValueOf(5))
	fmt.Println(rv.Type(), rv, reflect.DeepEqual(rv.Interface(), append(a, 5)))
	r2, ok := rv.Interface().([]Any)
	fmt.Println(r2, ok)
	rs := reflect.MakeSlice(reflect.TypeOf(a), 1, 1)
	fmt.Println(rs.Type() == reflect.TypeOf([]Any{}), reflect.SliceOf(reflect.TypeOf(a).Elem()) == reflect.TypeOf(a), reflect.TypeOf([]Else{}) == reflect.TypeOf(a))
	fmt.Printf("%T %T\n", Named(a), []Any(Named(a)))
	fmt.Println(name[[]Any](), name[map[string]Any](), name[func(Any) Any](), name[[]any]())
	fmt.Println(is[[]Any](a), is[[]Any](h.A), kind(h.A), is[[]Any](gen(a)))
	var s fmt.Stringer
	fmt.Printf("%T %T %T\n", []Str{}, []fmt.Stringer{s}, [][]Any{a})
	la := []lib.Any{1}
	fmt.Printf("%T %T\n", la, map[string]lib.Any{})
	fmt.Println(kind(la), lib.IsArgs(la), lib.IsArgs(a), lib.IsArgs(lib.Args{1}), reflect.TypeOf(lib.Args{}).Elem())
	arrays()
	more()
}
