package main

import (
	"fmt"
	"math"
	"reflect"
)

type info struct {
	n int
	f func()
}

type holder struct {
	num  float64
	info info
	arr  [2]info
}

type msg struct{ mi *info }

var table = make([]info, 2)

func at(i int) *info { return &table[i] }

func main() {
	for i := range table {
		table[i] = info{i, func() {}}
	}
	h := &holder{num: math.NaN(), info: info{1, func() {}}}
	h.arr[1].f = func() {}
	v := info{2, func() {}}

	fmt.Println("slice element:", at(0) == at(0), reflect.DeepEqual(at(0), at(0)))
	fmt.Println("in a struct:", reflect.DeepEqual(&msg{at(1)}, &msg{at(1)}))
	fmt.Println("array element:", reflect.DeepEqual(&h.arr[1], &h.arr[1]))
	fmt.Println("struct field:", reflect.DeepEqual(&h.info, &h.info))
	fmt.Println("NaN field:", reflect.DeepEqual(&h.num, &h.num))
	fmt.Println("variable:", reflect.DeepEqual(&v, &v))
	fmt.Println("others:", reflect.DeepEqual(at(0), at(1)), reflect.DeepEqual(at(0), &v))
}
