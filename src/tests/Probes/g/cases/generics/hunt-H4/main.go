package main

import (
	"fmt"
	"reflect"
	"sort"
)

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

type node struct {
	Name  string
	Kids  []*node
	priv  int
	Inner struct{ A, b int }
}

type Greeter interface{ Greet(string) string }
type en struct{}

func (en) Greet(n string) string { return "hi " + n }

func try(what string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: panic: %v\n", what, r)
		}
	}()
	f()
}

func main() {
	fmt.Println(reflect.TypeOf(Pair[string, []int]{}).String(), reflect.TypeOf(map[Pair[int, bool]]*node{}).String())
	fmt.Println(reflect.TypeOf(func(int, ...string) (bool, error) { return false, nil }).String(), reflect.TypeOf(make(chan<- [2]float32)).String())
	fmt.Println(reflect.TypeOf(struct {
		A int `k:"v"`
		b string
	}{}).String())
	pv := reflect.New(reflect.TypeOf(node{}))
	pv.Elem().FieldByName("Name").SetString("root")
	n := pv.Interface().(*node)
	fmt.Println(n.Name, pv.Type(), pv.Elem().NumField())
	s := reflect.MakeSlice(reflect.TypeOf([]int{}), 2, 5)
	s.Index(1).SetInt(7)
	s = reflect.Append(s, reflect.ValueOf(9))
	fmt.Println(s.Interface(), s.Len(), s.Cap())
	m := reflect.MakeMap(reflect.TypeOf(map[string]int{}))
	m.SetMapIndex(reflect.ValueOf("b"), reflect.ValueOf(2))
	m.SetMapIndex(reflect.ValueOf("a"), reflect.ValueOf(1))
	keys := m.MapKeys()
	sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })
	fmt.Println(keys, m.MapIndex(reflect.ValueOf("a")), m.Len())
	try("unexported Interface", func() { _ = reflect.ValueOf(node{priv: 1}).FieldByName("priv").Interface() })
	try("unexported Set", func() { reflect.ValueOf(&node{}).Elem().FieldByName("priv").SetInt(1) })
	try("unaddressable Set", func() { reflect.ValueOf(node{}).FieldByName("Name").SetString("x") })
	try("wrong kind", func() { reflect.ValueOf(3).SetString("x") })
	try("nil elem", func() { fmt.Println(reflect.ValueOf((*node)(nil)).Elem().IsValid()) })
	try("call arity", func() { reflect.ValueOf(fmt.Sprint).Call(nil) })
	fmt.Println(reflect.ValueOf(node{priv: 3}).FieldByName("priv").Int(), reflect.ValueOf(node{}).FieldByName("Inner").Field(1).CanInterface())
	gt := reflect.TypeOf((*Greeter)(nil)).Elem()
	fmt.Println(gt.Kind(), gt.NumMethod(), gt.Method(0).Name, gt.Method(0).Type, reflect.TypeOf(en{}).Implements(gt), reflect.TypeOf(1).Implements(gt))
	var g Greeter = en{}
	fmt.Println(reflect.ValueOf(g).MethodByName("Greet").Call([]reflect.Value{reflect.ValueOf("bob")})[0])
	fn := reflect.MakeFunc(reflect.TypeOf(func(int, int) int { return 0 }), func(args []reflect.Value) []reflect.Value {
		return []reflect.Value{reflect.ValueOf(int(args[0].Int() * args[1].Int()))}
	})
	mul := fn.Interface().(func(int, int) int)
	fmt.Println(mul(6, 7))
	var x any = 3.5
	v := reflect.ValueOf(&x).Elem()
	fmt.Println(v.Kind(), v.Elem().Kind(), v.Elem().Float())
	v.Set(reflect.ValueOf("now a string"))
	fmt.Println(x, reflect.Zero(reflect.TypeOf(node{})).Interface().(node).Kids == nil, reflect.ValueOf(nil).IsValid())
	fmt.Println(reflect.DeepEqual([]int{}, []int(nil)), reflect.DeepEqual(map[int][]int{1: {1}}, map[int][]int{1: {1}}), reflect.DeepEqual(&node{Name: "a"}, &node{Name: "a"}))
	sw := reflect.Swapper([]string{"a", "b", "c"})
	_ = sw
	conv := reflect.ValueOf(65).Convert(reflect.TypeOf(""))
	fmt.Println(conv.Interface(), reflect.ValueOf(int8(-1)).Convert(reflect.TypeOf(uint16(0))).Uint())
}
