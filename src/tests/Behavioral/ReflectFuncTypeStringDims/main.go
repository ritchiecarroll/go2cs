// ReflectFuncTypeStringDims: an unnamed func type's String() (and so %T) spells each array parameter or result whose
// length the descriptor carries with that length, as Go does: func([2]int), not func([]int). In(i).Len() and
// Out(i).Len() already answered the carried length; only the spelling dropped it.
//
// The tail pins the positions whose length the descriptor does not carry yet (KnownIssues, beside the
// dims-less refusal): each must refuse by name, never answer a wrong length. Their String() still spells []T there.
package main

import (
	"fmt"
	"reflect"
	"strings"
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

func elems([][2]int, map[string][2]int, chan [2]int) {}
func varArr(...[2]int)                               {}
func mapKey(map[[2]int]bool)                         {}

func show(name string, t reflect.Type) {
	fmt.Println(name+":", t.String())
}

// lenOrRefusal prints "ok" for Go's length or for go2cs's refusal by name ("... is not known"), and WRONG for a
// silent wrong length; any other panic prints its text. So the output matches go run while a position refuses,
// stays matched once the length is carried, and goes red if a refusal ever turns into a wrong length.
func lenOrRefusal(name string, want int, f func() int) {
	defer func() {
		if r := recover(); r != nil {
			s := fmt.Sprint(r)
			if strings.HasPrefix(s, "runtime error: ") && strings.Contains(s, "is not known") {
				fmt.Printf("%-40s ok\n", name)
				return
			}
			fmt.Printf("%-40s panic: %v\n", name, r)
		}
	}()
	if n := f(); n != want {
		fmt.Printf("%-40s WRONG: len %d, want %d\n", name, n, want)
		return
	}
	fmt.Printf("%-40s ok\n", name)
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

	fmt.Println("Positions whose length is not carried (refuse by name, KnownIssues):")
	var s S
	lenOrRefusal("method value In(0)", 2, func() int { return reflect.TypeOf(s.M).In(0).Len() })
	lenOrRefusal("method value Out(0)", 3, func() int { return reflect.TypeOf(s.M).Out(0).Len() })
	lenOrRefusal("slice position Elem()", 2, func() int { return reflect.TypeOf(elems).In(0).Elem().Len() })
	lenOrRefusal("map position Elem()", 2, func() int { return reflect.TypeOf(elems).In(1).Elem().Len() })
	lenOrRefusal("chan position Elem()", 2, func() int { return reflect.TypeOf(elems).In(2).Elem().Len() })
	fo := reflect.FuncOf([]reflect.Type{reflect.SliceOf(a2), reflect.MapOf(reflect.TypeOf(""), a2)}, []reflect.Type{reflect.ChanOf(reflect.BothDir, a2)}, false)
	lenOrRefusal("FuncOf slice position Elem()", 2, func() int { return fo.In(0).Elem().Len() })
	lenOrRefusal("FuncOf map position Elem()", 2, func() int { return fo.In(1).Elem().Len() })
	lenOrRefusal("FuncOf chan position Elem()", 2, func() int { return fo.Out(0).Elem().Len() })
	lenOrRefusal("variadic element", 2, func() int { return reflect.TypeOf(varArr).In(0).Elem().Len() })
	lenOrRefusal("map key position Key()", 2, func() int { return reflect.TypeOf(mapKey).In(0).Key().Len() })
	var nf func([2]int)
	lenOrRefusal("nil func value In(0)", 2, func() int { return reflect.TypeOf(nf).In(0).Len() })
}
