package main

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
)

// mfPair is a struct no func type in this program names.
type mfPair struct {
	A int
	B string
}

// call makes a func of type t from fn and calls it through reflect, printing the results.
func call(tag string, t reflect.Type, fn func([]reflect.Value) []reflect.Value, args ...reflect.Value) {
	if len(os.Args) > 1 && os.Args[1] != tag[:1] {
		return
	}
	f := reflect.MakeFunc(t, fn)
	out := f.Call(args)
	parts := make([]string, len(out))
	for i, v := range out {
		parts[i] = fmt.Sprint(v.Interface())
	}
	fmt.Println(tag, f.Type() == t, strings.Join(parts, " "))
}

func main() {
	f64T, intT, boolT := reflect.TypeOf(0.0), reflect.TypeOf(0), reflect.TypeOf(false)
	errT := reflect.TypeOf((*error)(nil)).Elem()
	strT, i16T, u8T := reflect.TypeOf(""), reflect.TypeOf(int16(0)), reflect.TypeOf(uint8(0))
	pairT := reflect.TypeOf(mfPair{})

	// 6: func(float64) ([2]int, bool, error), a type no code declares.
	t6 := reflect.FuncOf([]reflect.Type{f64T}, []reflect.Type{reflect.ArrayOf(2, intT), boolT, errT}, false)
	call("6 array bool error:", t6, func(a []reflect.Value) []reflect.Value {
		n := int(a[0].Float())
		arr := reflect.New(reflect.ArrayOf(2, intT)).Elem()
		arr.Index(0).SetInt(int64(n))
		arr.Index(1).SetInt(int64(n * 2))
		return []reflect.Value{arr, reflect.ValueOf(true), reflect.ValueOf(errors.New("e6"))}
	}, reflect.ValueOf(3.0))

	// 7: func(mfPair) (mfPair, uint8).
	t7 := reflect.FuncOf([]reflect.Type{pairT}, []reflect.Type{pairT, u8T}, false)
	call("7 struct uint8:", t7, func(a []reflect.Value) []reflect.Value {
		p := a[0].Interface().(mfPair)
		return []reflect.Value{reflect.ValueOf(mfPair{p.A + 1, p.B + "!"}), reflect.ValueOf(uint8(7))}
	}, reflect.ValueOf(mfPair{6, "six"}))

	// 8: nine results, past seven, so the C# tuple nests.
	outs8 := []reflect.Type{intT, intT, intT, intT, intT, intT, intT, strT, boolT}
	t8 := reflect.FuncOf([]reflect.Type{intT}, outs8, false)
	call("8 nine results:", t8, func(a []reflect.Value) []reflect.Value {
		b := int(a[0].Int())
		out := make([]reflect.Value, 0, 9)
		for i := 0; i < 7; i++ {
			out = append(out, reflect.ValueOf(b+i))
		}
		return append(out, reflect.ValueOf("eight"), reflect.ValueOf(true))
	}, reflect.ValueOf(10))

	// 9: a variadic func type no code declares, nothing registered for its family.
	vt := reflect.FuncOf([]reflect.Type{strT, reflect.SliceOf(i16T)}, []reflect.Type{i16T, strT}, true)
	call("9 variadic:", vt, func(a []reflect.Value) []reflect.Value {
		var sum int16
		for i := 0; i < a[1].Len(); i++ {
			sum += int16(a[1].Index(i).Int())
		}
		return []reflect.Value{reflect.ValueOf(sum), reflect.ValueOf(a[0].String())}
	}, reflect.ValueOf("k"), reflect.ValueOf(int16(2)), reflect.ValueOf(int16(3)))

	// 0: the workaround: a signature like case 6's that the program declares; FuncOf returns the declared type.
	// (Its own signature, so the declaration cannot reach case 6.)
	var declared func(int8) ([3]int16, bool, error)
	i8T, i16A := reflect.TypeOf(int8(0)), reflect.ArrayOf(3, i16T)
	t0 := reflect.FuncOf([]reflect.Type{i8T}, []reflect.Type{i16A, boolT, errT}, false)
	if len(os.Args) == 1 || os.Args[1] == "0" {
		fmt.Println("0 declared is FuncOf:", reflect.TypeOf(declared) == t0)
	}
	call("0 declared:", t0, func(a []reflect.Value) []reflect.Value {
		n := int16(a[0].Int())
		return []reflect.Value{reflect.ValueOf([3]int16{n, 2 * n, 3 * n}), reflect.ValueOf(true), reflect.Zero(errT)}
	}, reflect.ValueOf(int8(4)))
}
