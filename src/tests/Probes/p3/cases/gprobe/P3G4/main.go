// Review probe: two instantiations of another package's generic struct, each asserted to one interface.
package main

import (
	"fmt"
	"sync"

	"go2cs/P3G4/lib"
)

type adder[K comparable, V lib.Number] interface {
	Add(K, V) V
	Len() int
}

func main() {
	var a lib.Guarded[string, int]
	var b lib.Guarded[string, int64]
	var la sync.Locker = &a
	var lb sync.Locker = &b
	la.Lock()
	lb.Lock()
	fmt.Println("01", a.TryLock(), b.TryLock())
	la.Unlock()
	lb.Unlock()
	var x adder[string, int] = &a
	var y adder[string, int64] = &b
	fmt.Println("02", x.Add("k", 1), y.Add("k", 2), x.Len(), y.Len())
	s1 := lib.Stamp[int]{Tag: 1}
	s2 := lib.Stamp[string]{Tag: "t"}
	var f1 fmt.Stringer = s1
	var f2 fmt.Stringer = s2
	fmt.Println("03", f1.String() == f2.String(), s1.Label(), s2.Label())
}
