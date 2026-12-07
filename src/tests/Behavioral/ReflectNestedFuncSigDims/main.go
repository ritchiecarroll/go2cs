// ReflectNestedFuncSigDims guards the array lengths of a func type that is itself a parameter of another
// signature. C# spells every [N]T as one array<T>, so `func(f func([2]uintptr, M) [2]uintptr)` emits f as a bare
// Func<array<uintptr>, M, array<uintptr>> that every length shares, and f has no value to measure: its own
// signature's lengths reach reflect only if the parameter states them. reflect's TestReflectMakeFuncCallABI asks
// exactly this (fnTyp := TypeOf(callFn).In(0), then quick.Value(fnTyp.In(i))), so each line below reads a length
// through a nested func type, and the flow at the end replays that test's MakeFunc, Call and DeepEqual over one.
// A signature's OWN results carry their lengths too (a declaration states them, a func literal and an interface
// member carry them on the return value), and FuncOf composes the same lengths from the types it is given, so a FuncOf over arrays is the
// type TypeOf reads off the matching declaration.
//
// Positions whose lengths are not carried yet (a func-typed struct field, a func var behind a pointer) refuse by
// name; lenOrRefusal prints "ok" for Go's answer or for that refusal, and WRONG for a
// silent wrong length, so the output stays identical to go run while they refuse.
package main

import (
	"fmt"
	"reflect"
	"strings"
)

type M struct{}

type R struct{}

func (R) Meth(f func([6]byte)) {}

type S struct{ F func([7]byte) }

type IR interface{ Get() [4]int32 }

func nestedDecl(f func([2]uintptr, M) [2]uintptr, a0 [2]uintptr) [2]uintptr { return f(a0, M{}) }

func mixed(f func(int, [1]uint32, float64, M) (int, [1]uint32, float64), a0 int, a1 [1]uint32, a2 float64) (int, [1]uint32, float64) {
	return f(a0, a1, a2, M{})
}

func deeper(g func(h func([3]int32) [4]int8)) {}

func ptrNested(load func(*[48]byte)) {}

func multiDim(f func([2][3]uint16)) {}

func retArr() [4]int32 { return [4]int32{} }

func takesArr(a [3]uint8, p *[5]int16) [2]uintptr { return [2]uintptr{} }

func show(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%-48s panic: %v\n", name, r)
		}
	}()
	fmt.Printf("%-48s %v\n", name, f())
}

func lenOrRefusal(name string, want int, f func() int) {
	defer func() {
		if r := recover(); r != nil {
			s := fmt.Sprint(r)
			if strings.HasPrefix(s, "runtime error: ") && strings.Contains(s, "is not known") {
				fmt.Printf("%-48s ok\n", name)
				return
			}
			fmt.Printf("%-48s panic: %v\n", name, r)
		}
	}()
	if n := f(); n != want {
		fmt.Printf("%-48s WRONG: len %d, want %d\n", name, n, want)
		return
	}
	fmt.Printf("%-48s ok\n", name)
}

// flow replays reflect_test's TestReflectMakeFuncCallABI over one nested func type: make a func of the type the
// callee's first parameter declares (its last parameter, M, is the test's magic value and is dropped on the way
// back), generate each other argument from that type's own parameter types, call the callee through reflect, and
// compare what comes back.
func flow(name string, callFn any) {
	show(name, func() any {
		fnTyp := reflect.TypeOf(callFn).In(0)
		fn := reflect.MakeFunc(fnTyp, func(args []reflect.Value) []reflect.Value { return args[:len(args)-1] })
		args := []reflect.Value{fn}
		for i := 0; i < fnTyp.NumIn()-1; i++ {
			v := reflect.New(fnTyp.In(i)).Elem()
			switch v.Kind() {
			case reflect.Array:
				for j := 0; j < v.Len(); j++ {
					v.Index(j).SetUint(uint64(7 + j))
				}
			case reflect.Int:
				v.SetInt(-3)
			case reflect.Float64:
				v.SetFloat(1.5)
			}
			args = append(args, v)
		}
		results := reflect.ValueOf(callFn).Call(args)
		var parts []string
		for i := range results {
			x, y := args[i+1].Interface(), results[i].Interface()
			if !reflect.DeepEqual(x, y) {
				return fmt.Sprintf("differ at %d: got %v, want %v", i, y, x)
			}
			parts = append(parts, fmt.Sprint(y))
		}
		return "equal " + strings.Join(parts, " ")
	})
}

func main() {
	nested := reflect.TypeOf(nestedDecl).In(0)

	fmt.Println("A func-typed parameter's own signature:")
	show("nested In(0).In(0).Len", func() any { return nested.In(0).Len() })
	show("nested In(0).In(0).String", func() any { return nested.In(0).String() })
	show("nested In(0).Out(0).Len", func() any { return nested.Out(0).Len() })
	show("nested Zero(In(0).In(0)).Len", func() any { return reflect.Zero(nested.In(0)).Len() })
	show("nested New(In(0).Out(0)).Elem().Len", func() any { return reflect.New(nested.Out(0)).Elem().Len() })
	show("nested In(0).In(1).Kind", func() any { return nested.In(1).Kind() })
	show("top-level In(1).Len", func() any { return reflect.TypeOf(nestedDecl).In(1).Len() })
	show("mixed In(0).In(1).Len", func() any { return reflect.TypeOf(mixed).In(0).In(1).Len() })
	show("mixed In(0).Out(1).Len", func() any { return reflect.TypeOf(mixed).In(0).Out(1).Len() })
	show("deeper In(0).In(0).In(0).Len", func() any { return reflect.TypeOf(deeper).In(0).In(0).In(0).Len() })
	show("deeper In(0).In(0).Out(0).Len", func() any { return reflect.TypeOf(deeper).In(0).In(0).Out(0).Len() })
	show("ptrNested In(0).In(0).Elem().Len", func() any { return reflect.TypeOf(ptrNested).In(0).In(0).Elem().Len() })
	show("multiDim In(0).In(0).Len", func() any { return reflect.TypeOf(multiDim).In(0).In(0).Len() })
	show("multiDim In(0).In(0).Elem().Len", func() any { return reflect.TypeOf(multiDim).In(0).In(0).Elem().Len() })
	show("lambda In(0).In(0).Len", func() any { return reflect.TypeOf(func(f func([5]byte)) {}).In(0).In(0).Len() })
	show("method Method(0).Type.In(1).In(0).Len", func() any { return reflect.TypeOf(R{}).Method(0).Type.In(1).In(0).Len() })

	fmt.Println("reflect_test's flow over a nested func type:")
	flow("flow nestedDecl", nestedDecl)
	flow("flow mixed", mixed)

	fmt.Println("A signature's own results:")
	show("decl result Out(0).Len", func() any { return reflect.TypeOf(retArr).Out(0).Len() })
	show("decl result Zero(Out(0)).Len", func() any { return reflect.Zero(reflect.TypeOf(retArr).Out(0)).Len() })
	show("nestedDecl own Out(0).Len", func() any { return reflect.TypeOf(nestedDecl).Out(0).Len() })
	show("mixed own Out(1).Len", func() any { return reflect.TypeOf(mixed).Out(1).Len() })
	show("lambda result Out(0).Len", func() any { return reflect.TypeOf(func() [3]int { return [3]int{} }).Out(0).Len() })
	show("iface method Out(0).Len", func() any { return reflect.TypeOf((*IR)(nil)).Elem().Method(0).Type.Out(0).Len() })

	fmt.Println("FuncOf over arrays is the matching declaration's type:")
	u2 := reflect.TypeOf([2]uintptr{})
	fRet := reflect.FuncOf(nil, []reflect.Type{reflect.TypeOf([4]int32{})}, false)
	show("FuncOf(retArr) == TypeOf(retArr)", func() any { return fRet == reflect.TypeOf(retArr) })
	show("FuncOf(retArr) Out(0).Len", func() any { return fRet.Out(0).Len() })
	fTakes := reflect.FuncOf([]reflect.Type{reflect.TypeOf([3]uint8{}), reflect.TypeOf(&[5]int16{})}, []reflect.Type{u2}, false)
	show("FuncOf(takesArr) == TypeOf(takesArr)", func() any { return fTakes == reflect.TypeOf(takesArr) })
	show("FuncOf(takesArr) In(0).Len", func() any { return fTakes.In(0).Len() })
	show("TypeOf(takesArr) In(0).Len", func() any { return reflect.TypeOf(takesArr).In(0).Len() })
	show("FuncOf(takesArr) In(1).Elem().Len", func() any { return fTakes.In(1).Elem().Len() })
	show("TypeOf(takesArr) In(1).Elem().Len", func() any { return reflect.TypeOf(takesArr).In(1).Elem().Len() })
	show("FuncOf(takesArr) Out(0).Len", func() any { return fTakes.Out(0).Len() })
	show("TypeOf(takesArr) Out(0).Len", func() any { return reflect.TypeOf(takesArr).Out(0).Len() })
	fNested := reflect.FuncOf([]reflect.Type{nested, u2}, []reflect.Type{u2}, false)
	show("FuncOf(nestedDecl) == TypeOf(nestedDecl)", func() any { return fNested == reflect.TypeOf(nestedDecl) })
	show("FuncOf(nestedDecl) In(0).Out(0).Len", func() any { return fNested.In(0).Out(0).Len() })
	show("FuncOf(nestedDecl) Out(0).Len", func() any { return fNested.Out(0).Len() })

	fmt.Println("Positions not carried yet (refuse by name):")
	lenOrRefusal("field Field(0).Type.In(0).Len", 7, func() int { return reflect.TypeOf(S{}).Field(0).Type.In(0).Len() })
	var g func([8]byte)
	lenOrRefusal("var TypeOf(&g).Elem().In(0).Len", 8, func() int { return reflect.TypeOf(&g).Elem().In(0).Len() })
}
