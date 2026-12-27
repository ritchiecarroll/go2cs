// A struct type made by reflect.StructOf with arrays in it: a copy of a value has arrays of its own, a store into a variable goes
// into the arrays it has, and a new value has its arrays whole, also inside a field that is a struct.
package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
)

type arr [3]int
type S struct {
	A [3]int
	N string
}
type deep struct {
	s S
	m [2]S
}

func (a arr) Sum() int { return a[0] + a[1] + a[2] }

func field(n string, t reflect.Type) reflect.StructField {
	return reflect.StructField{Name: n, Type: t}
}
func new2(st reflect.Type) (a, b reflect.Value) {
	return reflect.New(st).Elem(), reflect.New(st).Elem()
}

func main() {
	uuid := reflect.StructOf([]reflect.StructField{field("ID", reflect.TypeFor[[4]byte]()), field("N", reflect.TypeFor[int]()), field("S", reflect.TypeFor[[]int]())})
	n, m := new2(uuid)
	view, el := m.Field(0).Slice(0, 4).Bytes(), m.Field(0).Index(0).Addr().Interface().(*byte)
	n.Field(0).Index(0).SetUint(1)
	n.Field(2).Set(reflect.ValueOf([]int{1}))
	m.Set(n)
	n.Field(0).Index(0).SetUint(2)
	n.Field(2).Index(0).SetInt(5)
	fmt.Println("set", n, m, view, *el)
	var rows []any
	row := reflect.New(uuid).Elem()
	for i := range 3 {
		row.Field(0).Index(1).SetUint(uint64(i))
		rows = append(rows, row.Interface())
	}
	fmt.Println("rows", rows)
	sl := reflect.MakeSlice(reflect.SliceOf(uuid), 1, 1)
	fmt.Println("zero slice", sl)
	for i := range 3 {
		row.Field(0).Index(2).SetUint(uint64(i))
		sl = reflect.Append(sl, row)
	}
	sl.Index(0).Set(sl.Index(3))
	sl.Index(3).Field(0).Index(3).SetUint(9)
	fmt.Println("append", sl)
	reflect.Copy(sl, sl.Slice(2, 4))
	sl.Index(2).Field(0).Index(0).SetUint(7)
	reflect.Swapper(sl.Interface())(0, 3)
	fmt.Println("copy, swap", sl)
	key := reflect.StructOf([]reflect.StructField{field("K", reflect.TypeFor[[2]int]()), field("T", reflect.TypeFor[string]())})
	k1, k2 := new2(key)
	mp := reflect.MakeMap(reflect.MapOf(key, uuid))
	mp.SetMapIndex(k1, row)
	k1.Field(0).Index(0).SetInt(1)
	mp.SetMapIndex(k1, n)
	row.Field(0).Index(0).SetUint(99)
	k2.Field(0).Index(0).SetInt(1)
	fmt.Println("map", mp.Len(), mp.MapIndex(k2), k1.Interface() == k2.Interface(), k1.Equal(k2), mp.MapIndex(reflect.Zero(key)))
	am := map[any]int{k1.Interface(): 1}
	am[k2.Interface()]++
	k2.Field(0).Index(1).SetInt(1)
	am[k2.Interface()]++
	fmt.Println("any keys", len(am), am[k1.Interface()], k1.Interface() == k2.Interface())
	ch := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, uuid), 1)
	ch.Send(n)
	n.Field(0).Index(0).SetUint(50)
	r, _ := ch.Recv()
	fmt.Println("chan", r, n)

	all := reflect.StructOf([]reflect.StructField{field("A", reflect.TypeFor[arr]()), field("S", reflect.TypeFor[S]()), field("D", reflect.TypeFor[deep]()),
		field("U", uuid), field("X", reflect.ArrayOf(2, uuid)), field("G", reflect.TypeFor[[2][2]string]()), field("P", reflect.TypeFor[*[2]int]()), field("M", reflect.TypeFor[map[string][2]int]()), field("I", reflect.TypeFor[any]())})
	a, b := new2(all)
	fmt.Println("zero", a, a.IsZero())
	a.Field(0).Index(2).SetInt(3)
	a.Field(1).Field(0).Index(1).SetInt(4)
	a.Field(3).Field(0).Index(0).SetUint(5)
	a.Field(4).Index(1).Field(0).Index(2).SetUint(6)
	a.Field(5).Index(1).Index(0).SetString("g")
	a.Field(6).Set(reflect.ValueOf(&[2]int{1, 2}))
	a.Field(7).Set(reflect.ValueOf(map[string][2]int{"m": {3}}))
	a.Field(8).Set(reflect.ValueOf([2]int{8, 8}))
	b.Set(a)
	c := reflect.ValueOf(a.Interface())
	a.Field(0).Index(2).SetInt(-3)
	a.Field(1).Field(0).Index(1).SetInt(-4)
	a.Field(3).Field(0).Index(0).SetUint(105)
	a.Field(4).Index(1).Field(0).Index(2).SetUint(106)
	a.Field(5).Index(1).Index(0).SetString("changed")
	a.Field(6).Elem().Index(0).SetInt(100)
	for _, v := range []reflect.Value{a, b, c} {
		fmt.Println(v.Field(0), v.Field(1), v.Field(2), v.Field(3), v.Field(4), v.Field(5), v.Field(6).Elem(), v.Field(7), v.Field(8))
	}
	fmt.Println(reflect.DeepEqual(b.Interface(), c.Interface()), reflect.DeepEqual(a.Interface(), b.Interface()), b.Field(0).Interface().(arr).Sum())
	z := reflect.Zero(all)
	a.SetZero()
	fmt.Println(a.IsZero(), z.Field(4), a.Field(1))

	emb := reflect.StructOf([]reflect.StructField{{Name: "S", Type: reflect.TypeFor[S](), Anonymous: true}, {Name: "Arr", Type: reflect.TypeFor[[2]bool](), Tag: `json:"flags"`}})
	x, y := new2(emb)
	if err := json.Unmarshal([]byte(`{"A":[1,2,3],"N":"n","flags":[true]}`), x.Addr().Interface()); err != nil {
		fmt.Println(err)
	}
	y.Set(x)
	x.FieldByName("A").Index(0).SetInt(100)
	x.Field(1).Index(1).SetBool(true)
	o, _ := json.Marshal(y.Interface())
	fmt.Println(string(o), x, emb)
	type own struct {
		ID [4]byte
		N  int
		S  []int
	}
	conv := m.Convert(reflect.TypeFor[own]()).Interface().(own)
	back := reflect.ValueOf(conv).Convert(uuid)
	conv.ID[0] = 200
	m.Field(0).Index(1).SetUint(201)
	fmt.Println(conv.ID, back.Field(0), m.Field(0))
	ps := reflect.New(uuid)
	ps.Elem().Set(m)
	ps2 := reflect.New(uuid)
	ps2.Elem().Set(ps.Elem())
	ps.Elem().Field(0).Set(reflect.ValueOf([4]byte{1, 1, 1, 1}))
	fmt.Println(ps.Elem(), ps2.Elem(), m)
	fs := reflect.FuncOf([]reflect.Type{uuid}, []reflect.Type{uuid}, false)
	f := reflect.MakeFunc(fs, func(in []reflect.Value) []reflect.Value {
		v := reflect.New(uuid).Elem()
		v.Set(in[0])
		v.Field(0).Index(3).SetUint(77)
		return []reflect.Value{v}
	})
	res := f.Call([]reflect.Value{m})[0]
	fmt.Println(res, m, slices.Equal(view, m.Field(0).Slice(0, 4).Bytes()))
}
