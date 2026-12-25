// Review probe: ONE instantiation of another package's generic struct, asserted through the methods it
// promotes from a third package.
package main

import (
	"fmt"
	"sync"

	"go2cs/P3G8/lib"
)

func isLocker(v any) bool { _, ok := v.(sync.Locker); return ok }

func main() {
	var a lib.Guarded[string, int]
	var la sync.Locker = &a
	la.Lock()
	fmt.Println("01", a.TryLock(), isLocker(&a), isLocker(a))
	la.Unlock()
	fmt.Println("02", a.TryLock())
	var f fmt.Stringer = lib.Stamp[int]{Tag: 1}
	_, ok := any(lib.Stamp[int]{Tag: 2}).(fmt.Stringer)
	fmt.Println("03", f.String(), ok)
	var p lib.Plain
	var lp sync.Locker = &p
	lp.Lock()
	fmt.Println("04", p.TryLock(), isLocker(&p))
	var tw lib.Twice[string]
	var ft fmt.Stringer = tw
	fmt.Println("05", ft.String(), isLocker(&tw))
}
