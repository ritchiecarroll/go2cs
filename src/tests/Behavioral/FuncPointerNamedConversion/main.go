package main

import (
	"fmt"
	"reflect"
	"runtime"
)

// Guards a func value converted to a named func type: Go's conversion keeps the funcval, so %p,
// reflect's Value.Pointer and runtime.FuncForPC answer for Wrapper(f) exactly what they answer for f.
// The converted conversion is a delegate over the source delegate (new Wrapper(f)); every reader of
// the func token must see through it. client-go rest's TestConfigSprint prints such a field with %v
// and builds its expectation with %p of the source variable.

type Wrapper func(int) int

type Holder struct{ W Wrapper }

var lit = func(x int) int { return x + 1 }

func decl(x int) int { return x + 2 }

func pointerOf(fn any) uintptr { return reflect.ValueOf(fn).Pointer() }

func main() {
	// A func literal held in a variable: the shape that diverged.
	fmt.Println("literal verb p:", fmt.Sprintf("%p", Wrapper(lit)) == fmt.Sprintf("%p", lit))
	fmt.Println("literal Pointer:", pointerOf(Wrapper(lit)) == pointerOf(lit))
	fmt.Println("field verb v:", fmt.Sprintf("%v", Holder{W: lit}) == fmt.Sprintf("{%p}", lit))
	litName := runtime.FuncForPC(pointerOf(lit)).Name()
	fmt.Println("literal name kept:", runtime.FuncForPC(pointerOf(Wrapper(lit))).Name() == litName) // a control: true before the fix too

	// A declared function: the control, and a name Go spells.
	fmt.Println("declared verb p:", fmt.Sprintf("%p", Wrapper(decl)) == fmt.Sprintf("%p", decl))
	fmt.Println("declared Pointer:", pointerOf(Wrapper(decl)) == pointerOf(decl))
	fmt.Println("declared name:", runtime.FuncForPC(pointerOf(Wrapper(decl))).Name())

	// The converted value still calls its source.
	fmt.Println("calls:", Wrapper(lit)(1), Wrapper(decl)(1))
}
