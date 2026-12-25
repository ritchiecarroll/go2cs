package main

import (
	"fmt"
	"reflect"
)

type M1 map[string][2]int8
type M2 M1
type S1 [][2]int8
type S2 S1

func main() {
	fmt.Println(reflect.TypeOf(M2{"a": {1}}) == reflect.TypeOf(M2(nil)), reflect.TypeOf(M2{}) == reflect.TypeFor[M2]())
	reg := map[reflect.Type]string{reflect.TypeFor[M2](): "found"}
	fmt.Println(reg[reflect.TypeOf(M2{"a": {1}})], reflect.DeepEqual([]M2{{"a": {1}}}, []M2{{"a": {1}}}), reflect.DeepEqual([]any{M2{"a": {1}}, M2{}}[0], M2{"a": {1}}))
	v := reflect.New(reflect.TypeFor[M2]()).Elem()
	v.Set(reflect.ValueOf(M2{"b": {3}}))
	fmt.Println(v.Interface())
}
