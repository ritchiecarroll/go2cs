package main

import (
	"fmt"
	"reflect"
)

type Z [0][2]rune
type Y [0]int
type W [2][0]int

func main() {
	fmt.Printf("%T %#v\n", [2]Z{}, [2]Z{})
	fmt.Printf("%T %#v\n", [2]Y{}, [2]Y{})
	fmt.Printf("%T %#v\n", [3][0]int{}, [3][0]int{})
	fmt.Printf("%T %T %#v\n", W{}, []W{{}}, []Z{{}})
	fmt.Println(reflect.TypeOf([2]Z{}).Len(), reflect.TypeOf([2]Z{}) == reflect.TypeOf([2]Z{}), reflect.TypeOf([2]Z{}).Elem())
	fmt.Println(reflect.TypeOf([2]Z{}) == reflect.TypeOf([3]Z{}), any([2]Z{}) == any([2]Z{}))
	var a any = [2]Z{}
	_, ok2 := a.([2]Z)
	_, ok3 := a.([3]Z)
	fmt.Println(ok2, ok3)
}
