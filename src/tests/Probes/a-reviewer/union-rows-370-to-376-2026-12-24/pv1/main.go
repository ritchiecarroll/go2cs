// An array pointer made by a conversion over memory that is not an array of that length: a struct, a field, a slice,
// a longer array, an integer. Each unit reads and writes through the view.
package main

import (
	"fmt"
	"unsafe"
)

type T3 struct{ A, B, C int }

func unit(tag string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(tag, "panic")
		}
	}()
	fmt.Println(tag, f())
}

func main() {
	unit("01 store whole over a struct", func() any {
		t3 := T3{1, 2, 3}
		pt := (*[2]int)(unsafe.Pointer(&t3))
		*pt = [2]int{9, 8}
		return fmt.Sprint(t3, *pt)
	})
	unit("02 read over a struct", func() any {
		t3 := T3{1, 2, 3}
		pt := (*[3]int)(unsafe.Pointer(&t3))
		return fmt.Sprint(pt[0], pt[2], *pt, len(pt))
	})
	unit("03 store element over a struct", func() any {
		t3 := T3{1, 2, 3}
		pt := (*[3]int)(unsafe.Pointer(&t3))
		pt[1] = 20
		t3.C = 30
		return fmt.Sprint(t3, pt[1], pt[2])
	})
	unit("04 range over a struct", func() any {
		t3 := T3{1, 2, 3}
		sum := 0
		for i, v := range (*[3]int)(unsafe.Pointer(&t3)) {
			sum += i * v
		}
		return sum
	})
	unit("05 slice of the view over a struct", func() any {
		t3 := T3{1, 2, 3}
		s := (*[3]int)(unsafe.Pointer(&t3))[:]
		s[2] = 33
		return fmt.Sprint(t3, s, len(s), cap(s))
	})
	unit("06 view over a field", func() any {
		t3 := T3{1, 2, 3}
		pf := (*[2]int)(unsafe.Pointer(&t3.B))
		pf[1] = 31
		*pf = [2]int{pf[0] + 10, pf[1] + 10}
		return fmt.Sprint(t3, *pf)
	})
	unit("07 view over a heap struct", func() any {
		h := &T3{1, 2, 3}
		p := (*[3]int)(unsafe.Pointer(h))
		p[2] = 30
		h.A = 10
		return fmt.Sprint(*h, *p)
	})
	unit("08 view over structs in a slice", func() any {
		ss := []T3{{1, 2, 3}, {4, 5, 6}}
		p := (*[6]int)(unsafe.Pointer(&ss[0]))
		p[5] = 60
		ss[1].A = 40
		return fmt.Sprint(ss, p[3], p[4], p[5])
	})
	unit("09 shorter view over an array", func() any {
		a := [4]int{1, 2, 3, 4}
		p2 := (*[2]int)(unsafe.Pointer(&a))
		*p2 = [2]int{9, 8}
		p2[1] = 7
		return fmt.Sprint(a, *p2)
	})
	unit("10 view over a slice", func() any {
		sv := []int{1, 2, 3, 4}
		ps := (*[2]int)(sv[1:])
		*ps = [2]int{9, 8}
		pm := (*[3]int)(unsafe.Pointer(&sv[1]))
		pm[2] = 7
		return fmt.Sprint(sv, *ps, *pm)
	})
	unit("11 bytes of an integer", func() any {
		var x uint32 = 0x01020304
		b := (*[4]byte)(unsafe.Pointer(&x))
		first := b[0]
		b[0] = 9
		return fmt.Sprint(first, *b, x)
	})
	unit("12 store whole over a heap struct", func() any {
		h := &T3{1, 2, 3}
		p := (*[2]int)(unsafe.Pointer(h))
		*p = [2]int{9, 8}
		return fmt.Sprint(*h, *p)
	})
	unit("13 store whole over a struct in a slice", func() any {
		ss := []T3{{1, 2, 3}, {4, 5, 6}}
		p := (*[2]int)(unsafe.Pointer(&ss[1]))
		*p = [2]int{9, 8}
		return fmt.Sprint(ss, *p)
	})
	unit("14 copy out and in over a struct", func() any {
		t3 := T3{1, 2, 3}
		pt := (*[3]int)(unsafe.Pointer(&t3))
		c := *pt
		c[0] = 100
		*pt = c
		return fmt.Sprint(t3, c)
	})
}
