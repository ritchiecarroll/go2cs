// Package-level var initializers whose func literals declare locals the converter must judge against the
// literal itself: a local named like a called builtin or like a package function used before it, a local
// func literal that is reassigned, and a local named elem beside an element address compare. The converter
// answers each by walking the enclosing function. An initializer has none: before 2026-12-09 one converted
// before any function read nothing there, and one converted after a function read that function's body.
// Neither holds the literal's locals, and every arm below failed to compile.
package main

import "fmt"

// Converted before any function.
var lenBefore = func() int {
	len := len("abcd")
	return len
}()

var helperBefore = func() int {
	x := helper()
	helper := 5
	return x + helper
}()

func helper() int { return 7 }

type box struct{ n int }

// add is converted before every initializer below. Its receiver is named s, and its body calls no builtin
// and no package function and declares no elem.
func (s *box) add(by int) int {
	s.n += by
	return s.n
}

// A local func literal that is reassigned is not a local function.
var reassigned = func() int {
	f := func() int { return 1 }
	g := f
	f = func() int { return 2 }
	return f()*10 + g()
}()

// A local named elem, whose box would take the name of the element address helper.
var elemCompare = func() bool {
	xs := []int{1, 2, 3}
	elem := 0
	q := &elem
	*q = 1
	return &xs[elem] == &xs[1]
}()

var lenAfter = func() int {
	len := len("abc")
	return len
}()

var helperAfter = func() int {
	x := helper()
	helper := 6
	return x + helper
}()

// A local with the last method's receiver name is not that receiver.
var receiverName = func() int {
	s := &box{n: 40}
	return s.add(2)
}()

func main() {
	fmt.Println("lenBefore:", lenBefore)
	fmt.Println("helperBefore:", helperBefore)
	fmt.Println("reassigned:", reassigned)
	fmt.Println("elemCompare:", elemCompare)
	fmt.Println("lenAfter:", lenAfter)
	fmt.Println("helperAfter:", helperAfter)
	fmt.Println("receiverName:", receiverName)
}
