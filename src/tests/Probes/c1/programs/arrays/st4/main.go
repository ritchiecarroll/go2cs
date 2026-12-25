package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

type M1 map[string][2]int8
type M2 M1
type K1 map[[2]int8]int
type K2 K1
type S1 [][2]int8
type S2 S1
type S3 S2
type C1 chan [2]int8
type C2 C1
type D1 <-chan int
type D2 D1
type P1 *[2]int8
type P2 P1
type A1 [2][3]int8
type A2 A1
type Z1 [0]int
type Z2 Z1
type SZ [][0]int
type SZ2 SZ
type F1 func([2]int8) [3]int8
type F2 F1

func check[T any](x T) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println("panic", e)
		}
	}()
	var z T
	t := reflect.TypeOf(x)
	fmt.Printf("%T %v %v\n", x, reflect.TypeOf(x) == reflect.TypeOf(z), reflect.TypeFor[[]T]().Elem() == t)
	switch t.Kind() {
	case reflect.Func:
		fmt.Println(t.In(0), t.Out(0))
		return
	case reflect.Map:
		fmt.Println(t.Key())
	case reflect.Chan:
		fmt.Println(t.ChanDir())
	}
	fmt.Println(t.Elem(), reflect.TypeOf(z).Elem(), reflect.New(t).Elem().Type() == t, reflect.Zero(t).Type() == t)
	if t.Kind() != reflect.Chan && t.Kind() != reflect.Pointer {
		fmt.Printf("%#v %#v\n", x, []T{x, z})
	}
}

func direct() {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println("panic", e)
		}
	}()
	fmt.Println(reflect.TypeOf(M2{"a": {1}}) == reflect.TypeFor[M2](), reflect.TypeOf(M2{}) == reflect.TypeOf(M2(nil)), reflect.TypeOf(K2{{1}: 1}) == reflect.TypeFor[K2](), reflect.TypeOf(K2{}) == reflect.TypeOf(K2(nil)),
		reflect.TypeOf(S2{{1}}) == reflect.TypeFor[S2](), reflect.TypeOf(S3{}) == reflect.TypeOf(S3(nil)), reflect.TypeOf(make(C2)) == reflect.TypeFor[C2](), reflect.TypeOf(D2(make(chan int))) == reflect.TypeFor[D2](), reflect.TypeOf(P2(nil)) == reflect.TypeFor[P2](), reflect.TypeOf(A2{}) == reflect.TypeFor[A2](), reflect.TypeOf(Z2{}) == reflect.TypeFor[Z2](), reflect.TypeFor[F2]() == reflect.TypeOf(F2(nil)))
	fmt.Println(reflect.TypeFor[M2]().Elem(), reflect.TypeFor[K2]().Key(), reflect.TypeFor[S3]().Elem(), reflect.TypeFor[C2]().Elem(), reflect.TypeFor[D2]().ChanDir(), reflect.TypeFor[P2]().Elem(), reflect.TypeFor[A2]().Elem(), reflect.TypeFor[Z2]().Len(), reflect.TypeFor[F2]().In(0))
	fmt.Printf("%#v %#v %#v %#v\n", [2]M2{{"a": {1}}}, [2]Z1{}, [2]Z2{}, []SZ2{{{}}})
	fmt.Println(reflect.MakeMap(reflect.TypeFor[M2]()).Interface(), reflect.MakeSlice(reflect.TypeFor[S3](), 1, 1).Interface(), reflect.New(reflect.TypeFor[A2]()).Elem())
	var m M2
	var s S3
	fmt.Println(json.Unmarshal([]byte(`{"a":[1,2]}`), &m), m, json.Unmarshal([]byte(`[[1,2],[3]]`), &s), s)
}

func main() {
	check(M2{"a": {1}})
	check(K2{{1}: 1})
	check(S2{{1}})
	check(S3{})
	check(make(C2, 1))
	check(D2(make(chan int)))
	check(P2(&[2]int8{}))
	check(A2{{1}})
	check(Z2{})
	check(SZ2{{}})
	check(F2(func([2]int8) (r [3]int8) { return }))
	direct()
}
