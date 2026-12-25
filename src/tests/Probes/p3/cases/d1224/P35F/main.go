// A defined type over unsafe.Pointer, to and from a uintptr.
package main

import (
	"fmt"
	"unsafe"
)

type impl unsafe.Pointer
type word uintptr
type alias = unsafe.Pointer

type num struct{ p impl }

func small(x int) impl        { return impl(uintptr(x)) }
func (n num) val() uintptr    { return uintptr(n.p) }
func (n num) isSmall() bool   { return uintptr(n.p) < 1<<16 }
func fromWord(w word) impl    { return impl(w) }
func toWord(i impl) word      { return word(i) }
func viaAlias(i impl) uintptr { return uintptr(alias(i)) }

func main() {
	n := num{small(42)}
	var zero impl
	fmt.Println(1, n.val(), n.isSmall(), uintptr(small(7))+1, zero == nil, uintptr(zero), small(0) == nil)

	w := toWord(small(300))
	back := fromWord(w + 1)
	fmt.Println(2, w, uintptr(back), viaAlias(back), impl(uintptr(w)) == small(300), small(5) == small(5), small(5) == small(6))

	x := 11
	p := impl(&x)
	q := impl(unsafe.Pointer(&x))
	*(*int)(unsafe.Pointer(p)) += 1
	*(*int)(p) += 1
	fmt.Println(3, x, p == q, uintptr(p) != 0, uintptr(p) == uintptr(unsafe.Pointer(&x)), uintptr(impl(&x)) == uintptr(q), num{p}.isSmall())

	const c uintptr = 9
	ws := []word{word(small(1)), word(impl(c)), toWord(impl(uintptr(3)))}
	m := map[impl]string{small(1): "one", small(2): "two"}
	fmt.Println(4, ws, m[small(2)], len(m), uintptr(unsafe.Pointer(small(8))), impl(unsafe.Pointer(uintptr(8))) == small(8))
}
