package main

import (
	"fmt"
	"reflect"
)

type one[V any] struct{ v V }

type two[V any] struct{ v V }

func (o one[V]) pin(v V) [2]V { return [2]V{o.v, v} }

func (t *two[V]) pin(v V) [3]V {
	defer func() {}()
	return [3]V{t.v, v}
}

func plain(f func(int) int) int { return f(1) }

func main() {
	o, t := one[int]{1}, two[int]{2}
	fmt.Println(o.pin(3), t.pin(4))
	fmt.Println(reflect.TypeOf(plain).String())
}
