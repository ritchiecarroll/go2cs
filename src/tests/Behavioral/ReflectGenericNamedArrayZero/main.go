package main

// reflect.Zero and reflect.New of a GENERIC named array (pair[int32]) once asked its wrapper
// for a length constructor it does not have, and died where recover() cannot see.

import (
	"fmt"
	"reflect"
)

type pair[T any] [2]T

type quad [4]int32

func main() {
	z := reflect.Zero(reflect.TypeOf(pair[int32]{}))
	fmt.Println("zero pair:", z.Len(), z.Type())
	n := reflect.New(reflect.TypeOf(pair[int32]{})).Elem()
	n.Index(1).SetInt(7)
	fmt.Println("new pair:", n.Len(), n.Interface())
	a := reflect.Zero(reflect.TypeOf([2]pair[int32]{}))
	fmt.Println("zero [2]pair:", a.Len(), a.Index(1).Len(), a.Type())
	b := reflect.New(reflect.ArrayOf(2, reflect.TypeOf(pair[int32]{}))).Elem()
	b.Index(1).Index(0).SetInt(5)
	fmt.Println("new ArrayOf(2,pair):", b.Len(), b.Index(1).Len(), b.Interface())
	q := reflect.Zero(reflect.TypeOf(quad{}))
	fmt.Println("zero quad:", q.Len(), q.Type())
}
