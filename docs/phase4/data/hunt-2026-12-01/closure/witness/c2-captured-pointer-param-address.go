// C2: in a function whose pointer parameter (or pointer receiver) a closure captures, &v of that parameter does not
// compile (CS0029, ж<S> to S): &v renders the pointee's box, not a box holding the pointer.
package main

import "fmt"

type S struct{ n int }

func rebind(v *S) {
	f := func() { p := &v; *p = &S{n: 30} }
	f()
	fmt.Println(v.n) // Go: 30
}

func main() { rebind(&S{n: 1}) }
