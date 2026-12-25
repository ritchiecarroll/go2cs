// Repro for H's AOT finding: reflect's callVariadic builds the variadic tail with
// Array.CreateInstance(T). For a value-type T whose array type no compiled code names,
// Native AOT has no native code for T[]. Go prints the lines below; JIT should too.
package main

import (
	"fmt"
	"reflect"
)

type V struct{ a, b int }

func sum(prefix string, vs ...V) string {
	t := 0
	for _, v := range vs {
		t += v.a + v.b
	}
	return fmt.Sprint(prefix, len(vs), t)
}

func main() {
	f := reflect.ValueOf(sum)
	out := f.Call([]reflect.Value{reflect.ValueOf("n="), reflect.ValueOf(V{1, 2}), reflect.ValueOf(V{3, 4})})
	fmt.Println(out[0].String())
	out = f.CallSlice([]reflect.Value{reflect.ValueOf("s="), reflect.ValueOf([]V{{5, 6}})})
	fmt.Println(out[0].String())
}
