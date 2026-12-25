package main

import (
	"fmt"
	"reflect"
)

type box struct{ N int }

func one[T any](v T) any {
	type item struct{ V T }
	return item{v}
}

func two[K comparable, V any](k K, v V) any {
	type pair struct {
		K K
		V V
	}
	return []pair{{k, v}}
}

func plain[T any](v T) any {
	type fixed struct{ N int }
	return fixed{1}
}

func ptr[T any](v T) any {
	type item struct{ V T }
	return &item{v}
}

func mp[T any](v T) any {
	type key int
	return map[key]T{1: v}
}

type G[T any] struct{ v T }

func (g G[T]) in() any {
	type local struct{ V T }
	return local{g.v}
}

func lit[T any](v T) any {
	return func() any {
		type inner struct{ V T }
		return inner{v}
	}()
}

func outside() any {
	type item struct{ V int }
	return item{1}
}

func main() {
	for _, v := range []any{one(1), one("a"), one(box{1}), one([]int{1}), one(map[string]*box{}), two("k", 1.5), plain(1), plain("a"), ptr(1), mp("x"), G[int]{1}.in(), lit(1), outside(), one[any](1), one[error](nil), one(one(1))} {
		fmt.Printf("%T\n", v)
		fmt.Printf("%#v\n", v)
		t := reflect.TypeOf(v)
		fmt.Println(t.String(), t.Name(), t.Kind())
	}
	fmt.Println(reflect.TypeOf(plain(1)) == reflect.TypeOf(plain("a")), reflect.TypeOf(one(1)) == reflect.TypeOf(one(2)))
	_, ok := plain(1).(box)
	fmt.Println(ok)
	defer func() { fmt.Println(recover()) }()
	_ = one(1).(box)
}

type named interface{ Get() int }

func iface[T any](v T) any {
	type getter interface{ Get() T }
	return []getter{}
}

func fn[T any](v T) any {
	type f func(T) T
	return f(nil)
}

func partly[K comparable, V any](k K, v V) any {
	type onlyV struct{ V V }
	return onlyV{v}
}

func wrapped[T any](v T) any {
	type item struct{ V T }
	return G[item]{item{v}}
}

func init() {
	for _, v := range []any{iface(1), fn("a"), partly(1, "a"), one(one[int]), wrapped(1), one(G[int]{1})} {
		fmt.Printf("%T\n", v)
	}
}
