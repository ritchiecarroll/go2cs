// ReflectFuncTypeStringDims: an unnamed func type's String() (and so %T) spells each array parameter or result whose
// length the descriptor carries with that length, as Go does: func([2]int), not func([]int). In(i).Len() and
// Out(i).Len() already answered the carried length; only the spelling dropped it.
package main

import (
	"fmt"
	"reflect"
)

type S struct{}

func (S) M(a [2]int) [3]int { return [3]int{} }

func param([2]int)                                 {}
func result() [2]int                               { return [2]int{} }
func results(float64) ([2]int, bool, error)        { return [2]int{}, false, nil }
func multi([2][3]int) [4][5]uint8                  { return [4][5]uint8{} }
func pointer(*[3]int) *[4]int                      { return nil }
func nested(func([5]int) [6]int8)                  {}
func nestedResult() func([7]byte) [8]int16         { return nil }
func mixed(string, [2]int, ...int) ([3]int, error) { return [3]int{}, nil }

func show(name string, t reflect.Type) {
	fmt.Println(name+":", t.String())
}

func main() {
	show("param", reflect.TypeOf(param))
	show("result", reflect.TypeOf(result))
	show("results", reflect.TypeOf(results))
	show("multi-dim", reflect.TypeOf(multi))
	show("pointer", reflect.TypeOf(pointer))
	show("nested param", reflect.TypeOf(nested))
	show("nested param In(0)", reflect.TypeOf(nested).In(0))
	show("nested result", reflect.TypeOf(nestedResult))
	show("nested result Out(0)", reflect.TypeOf(nestedResult).Out(0))
	show("variadic tail", reflect.TypeOf(mixed))
	show("func literal", reflect.TypeOf(func(a [7]uint8) [8]int { return [8]int{} }))
	show("method expr", reflect.TypeOf(S.M))
	show("Method(0).Type", reflect.TypeOf(S{}).Method(0).Type)

	a2 := reflect.TypeOf([2]int{})
	errT := reflect.TypeOf((*error)(nil)).Elem()
	f := reflect.FuncOf([]reflect.Type{reflect.TypeOf(0.0)}, []reflect.Type{a2, reflect.TypeOf(true), errT}, false)
	show("FuncOf", f)
	fmt.Println("FuncOf is the declared type:", f == reflect.TypeOf(results))
	show("FuncOf nested", reflect.FuncOf([]reflect.Type{reflect.TypeOf(nested).In(0)}, []reflect.Type{a2}, false))

	fmt.Printf("%%T: %T\n", results)
	fmt.Printf("%%v of a Type: %v\n", reflect.TypeOf(param))
	fmt.Println("Value.Type:", reflect.ValueOf(multi).Type())
	fmt.Println("lengths:", reflect.TypeOf(results).Out(0).Len(), reflect.TypeOf(nested).In(0).Out(0).Len())
}
