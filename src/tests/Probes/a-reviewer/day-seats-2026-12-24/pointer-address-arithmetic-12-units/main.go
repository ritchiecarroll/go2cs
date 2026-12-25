// The classical arithmetic on the number of a pointer: offsets, alignment, differences, printing, map keys.
package main

import (
	"fmt"
	"unsafe"
)

type refs struct {
	a    int64
	name string
	b    int32
	c    int32
	p    *int64
	arr  [4]int64
	up   unsafe.Pointer
	m    map[string]int
	d    byte
	e    int64
}

type nums struct {
	a int64
	b int32
	c int32
	d [3]int64
	e byte
	f int64
}

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%02d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("%02d %s\n", n, f())
}

func num(p unsafe.Pointer) uintptr { return uintptr(p) }

func main() {
	s := &refs{a: 1, name: "n", b: 2, c: 3, p: new(int64), d: 4, e: 5}
	s.arr = [4]int64{10, 11, 12, 13}
	n := &nums{a: 1, b: 2, c: 3, d: [3]int64{7, 8, 9}, e: 4, f: 5}
	sl := make([]refs, 4)
	ns := make([]int64, 8)
	ps := make([]*int64, 4)
	base := uintptr(unsafe.Pointer(s))
	// 1. base + Offsetof names the field: read through it.
	show(1, func() string {
		return fmt.Sprint(*(*int64)(unsafe.Pointer(uintptr(unsafe.Pointer(s)) + unsafe.Offsetof(s.a))), *(*int32)(unsafe.Pointer(uintptr(unsafe.Pointer(s)) + unsafe.Offsetof(s.b))), *(*int32)(unsafe.Pointer(uintptr(unsafe.Pointer(s)) + unsafe.Offsetof(s.c))), *(*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(s)) + unsafe.Offsetof(s.d))), *(*int64)(unsafe.Pointer(uintptr(unsafe.Pointer(s)) + unsafe.Offsetof(s.e))), *(*int64)(unsafe.Pointer(uintptr(unsafe.Pointer(s)) + unsafe.Offsetof(s.arr) + 16)), *(*string)(unsafe.Pointer(uintptr(unsafe.Pointer(s)) + unsafe.Offsetof(s.name))))
	})
	// 2. and written through it.
	show(2, func() string {
		*(*int64)(unsafe.Pointer(uintptr(unsafe.Pointer(s)) + unsafe.Offsetof(s.e))) = 55
		*(*int32)(unsafe.Pointer(uintptr(unsafe.Pointer(s)) + unsafe.Offsetof(s.c))) = 33
		*(*int64)(unsafe.Pointer(uintptr(unsafe.Pointer(s)) + unsafe.Offsetof(s.arr) + 8)) = 111
		*(*int64)(unsafe.Add(unsafe.Pointer(s), unsafe.Offsetof(s.a))) = 9
		return fmt.Sprint(s.e, s.c, s.arr, s.a, s.b, s.name, s.d)
	})
	// 3. the number of a field's address is the base plus its offset.
	show(3, func() string {
		return fmt.Sprint(uintptr(unsafe.Pointer(&s.a)) == base, uintptr(unsafe.Pointer(&s.name))-base == unsafe.Offsetof(s.name), uintptr(unsafe.Pointer(&s.b))-base == unsafe.Offsetof(s.b), uintptr(unsafe.Pointer(&s.c))-base == unsafe.Offsetof(s.c), uintptr(unsafe.Pointer(&s.p))-base == unsafe.Offsetof(s.p), uintptr(unsafe.Pointer(&s.arr))-base == unsafe.Offsetof(s.arr), uintptr(unsafe.Pointer(&s.arr[2]))-base == unsafe.Offsetof(s.arr)+16, uintptr(unsafe.Pointer(&s.up))-base == unsafe.Offsetof(s.up), uintptr(unsafe.Pointer(&s.m))-base == unsafe.Offsetof(s.m), uintptr(unsafe.Pointer(&s.d))-base == unsafe.Offsetof(s.d), uintptr(unsafe.Pointer(&s.e))-base == unsafe.Offsetof(s.e))
	})
	// 4. differences of two addresses in one struct.
	show(4, func() string {
		return fmt.Sprint(uintptr(unsafe.Pointer(&s.c))-uintptr(unsafe.Pointer(&s.b)), uintptr(unsafe.Pointer(&s.e))-uintptr(unsafe.Pointer(&s.a)), uintptr(unsafe.Pointer(&s.p))-uintptr(unsafe.Pointer(&s.name)), uintptr(unsafe.Pointer(&s.up))-uintptr(unsafe.Pointer(&s.p)), uintptr(unsafe.Pointer(&s.m))-uintptr(unsafe.Pointer(&s.up)), uintptr(unsafe.Pointer(&s.arr[3]))-uintptr(unsafe.Pointer(&s.arr[0])), uintptr(unsafe.Pointer(&s.e))-uintptr(unsafe.Pointer(&s.m)), uintptr(unsafe.Pointer(&n.f))-uintptr(unsafe.Pointer(&n.b)), uintptr(unsafe.Pointer(&n.d[2]))-uintptr(unsafe.Pointer(n)))
	})
	// 5. differences in one slice: of structs with references, of numbers, of pointers.
	show(5, func() string {
		return fmt.Sprint(uintptr(unsafe.Pointer(&sl[1]))-uintptr(unsafe.Pointer(&sl[0])) == unsafe.Sizeof(sl[0]), uintptr(unsafe.Pointer(&sl[3]))-uintptr(unsafe.Pointer(&sl[1])) == 2*unsafe.Sizeof(sl[0]), uintptr(unsafe.Pointer(&sl[2].e))-uintptr(unsafe.Pointer(&sl[2])) == unsafe.Offsetof(sl[2].e), uintptr(unsafe.Pointer(&sl[3].p))-uintptr(unsafe.Pointer(&sl[1].p)) == 2*unsafe.Sizeof(sl[0]), uintptr(unsafe.Pointer(&ns[5]))-uintptr(unsafe.Pointer(&ns[2])), uintptr(unsafe.Pointer(&ps[3]))-uintptr(unsafe.Pointer(&ps[1])), uintptr(unsafe.Pointer(&sl[1].name))-uintptr(unsafe.Pointer(&sl[0].name)) == unsafe.Sizeof(sl[0]), uintptr(unsafe.Pointer(&sl[0])) < uintptr(unsafe.Pointer(&sl[1])), uintptr(unsafe.Pointer(&ps[0])) < uintptr(unsafe.Pointer(&ps[3])), uintptr(unsafe.Pointer(&s.name)) < uintptr(unsafe.Pointer(&s.p)), uintptr(unsafe.Pointer(&s.up)) > uintptr(unsafe.Pointer(&s.p)))
	})
	// 6. alignment.
	show(6, func() string {
		return fmt.Sprint(base%8, uintptr(unsafe.Pointer(&s.name))%8, uintptr(unsafe.Pointer(&s.b))%4, uintptr(unsafe.Pointer(&s.c))%8, uintptr(unsafe.Pointer(&s.p))%8, uintptr(unsafe.Pointer(&s.up))%8, uintptr(unsafe.Pointer(&s.m))%8, uintptr(unsafe.Pointer(&s.d))%8, uintptr(unsafe.Pointer(&sl[1]))%8, uintptr(unsafe.Pointer(&ps[1]))%8, uintptr(unsafe.Pointer(&ns[3]))%8, uintptr(unsafe.Pointer(n))%8, uintptr(unsafe.Pointer(&n.c))%8, uintptr(unsafe.Pointer(&n.e))%8, uintptr(unsafe.Pointer(&s.p))&7 == 0, (uintptr(unsafe.Pointer(&s.d))+7)&^7 == uintptr(unsafe.Pointer(&s.e)))
	})
	// 7. the same pointer has the same number twice, by every route, and prints the same.
	show(7, func() string {
		p := unsafe.Pointer(&s.p)
		q := unsafe.Pointer(&s.up)
		a, b := fmt.Sprintf("%p", p), fmt.Sprintf("%p", &s.p)
		c, d := fmt.Sprintf("%x", uintptr(p)), fmt.Sprintf("%#x", uintptr(p))
		e := fmt.Sprintf("%v", p)
		return fmt.Sprint(uintptr(p) == uintptr(p), num(p) == uintptr(unsafe.Pointer(&s.p)), a == b, "0x"+c == d, a == d, e == a, fmt.Sprintf("%p", q) == fmt.Sprintf("%p", &s.up), fmt.Sprintf("%p", s) == fmt.Sprintf("%#x", base), fmt.Sprintf("%p", &s.a) == fmt.Sprintf("%p", s), fmt.Sprintf("%p", s.p) == fmt.Sprintf("%#x", uintptr(unsafe.Pointer(s.p))), fmt.Sprintf("%p", &ps[1]) == fmt.Sprintf("%#x", uintptr(unsafe.Pointer(&ps[1]))), fmt.Sprintf("%d", uintptr(p)) == fmt.Sprint(uintptr(p)), len(a) > 4, a[:2])
	})
	// 8. a number as a map key, and in a set of seen addresses.
	show(8, func() string {
		m := map[uintptr]string{}
		m[uintptr(unsafe.Pointer(&s.a))] = "a"
		m[uintptr(unsafe.Pointer(&s.name))] = "name"
		m[uintptr(unsafe.Pointer(&s.p))] = "p"
		m[uintptr(unsafe.Pointer(&s.up))] = "up"
		m[uintptr(unsafe.Pointer(&s.m))] = "m"
		m[uintptr(unsafe.Pointer(&ps[2]))] = "ps2"
		m[uintptr(unsafe.Pointer(&sl[1]))] = "sl1"
		m[uintptr(unsafe.Pointer(s))] += "+base"
		seen := map[unsafe.Pointer]int{}
		for range 3 {
			seen[unsafe.Pointer(&s.p)]++
			seen[unsafe.Pointer(&s.up)]++
			seen[unsafe.Pointer(s)]++
			seen[unsafe.Pointer(&s.a)]++
			seen[unsafe.Pointer(&ps[2])]++
		}
		return fmt.Sprint(len(m), m[base], m[base+unsafe.Offsetof(s.name)], m[base+unsafe.Offsetof(s.p)], m[base+unsafe.Offsetof(s.up)], m[uintptr(unsafe.Pointer(&s.m))], m[uintptr(unsafe.Pointer(&ps[0]))+16], m[uintptr(unsafe.Pointer(&sl[0]))+unsafe.Sizeof(sl[0])], len(seen), seen[unsafe.Pointer(&s.p)], seen[unsafe.Pointer(s)], seen[unsafe.Pointer(&ps[2])])
	})
	// 9. the pointer field and the pointer word through base + offset, read as what they hold.
	show(9, func() string {
		*s.p = 77
		v := int64(88)
		s.up = unsafe.Pointer(&v)
		s.m = map[string]int{"k": 3}
		pp := *(**int64)(unsafe.Pointer(uintptr(unsafe.Pointer(s)) + unsafe.Offsetof(s.p)))
		up := *(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(s)) + unsafe.Offsetof(s.up)))
		mm := *(*map[string]int)(unsafe.Pointer(uintptr(unsafe.Pointer(s)) + unsafe.Offsetof(s.m)))
		return fmt.Sprint(*pp, pp == s.p, *(*int64)(up), up == s.up, mm["k"], len(mm))
	})
	// 10. walking a slice by its element size, numbers and structs with references.
	show(10, func() string {
		for i := range ns {
			ns[i] = int64(i * i)
		}
		for i := range sl {
			sl[i].e = int64(100 + i)
			sl[i].name = fmt.Sprint("s", i)
		}
		sum, names := int64(0), ""
		for i := range ns {
			sum += *(*int64)(unsafe.Pointer(uintptr(unsafe.Pointer(&ns[0])) + uintptr(i)*unsafe.Sizeof(ns[0])))
		}
		for i := range sl {
			e := (*refs)(unsafe.Pointer(uintptr(unsafe.Pointer(&sl[0])) + uintptr(i)*unsafe.Sizeof(sl[0])))
			sum += e.e
			names += e.name
			e.b = int32(i)
		}
		return fmt.Sprint(sum, names, sl[3].b, unsafe.Sizeof(sl[0]), unsafe.Sizeof(*n), unsafe.Offsetof(s.e), unsafe.Alignof(s.d))
	})
	// 11. nil, and numbers that are no pointer of ours.
	show(11, func() string {
		var np *refs
		var up unsafe.Pointer
		return fmt.Sprint(uintptr(unsafe.Pointer(np)), uintptr(up), unsafe.Pointer(uintptr(0)) == nil, unsafe.Pointer(np) == nil, uintptr(unsafe.Pointer(np))+unsafe.Offsetof(np.e), fmt.Sprintf("%p %v", up, up))
	})
	// 12. two different variables have different numbers, and a number compares with its own pointer.
	show(12, func() string {
		a, b := new(int64), new(int64)
		pa, pb := &a, &b
		return fmt.Sprint(uintptr(unsafe.Pointer(a)) != uintptr(unsafe.Pointer(b)), uintptr(unsafe.Pointer(pa)) != uintptr(unsafe.Pointer(pb)), unsafe.Pointer(pa) != unsafe.Pointer(pb), uintptr(unsafe.Pointer(pa)) == uintptr(unsafe.Pointer(&a)), uintptr(unsafe.Pointer(&s.p)) != uintptr(unsafe.Pointer(&s.up)), uintptr(unsafe.Pointer(&ps[0])) != uintptr(unsafe.Pointer(&ps[1])), unsafe.Pointer(uintptr(unsafe.Pointer(pa))) == unsafe.Pointer(pa), (**int64)(unsafe.Pointer(uintptr(unsafe.Pointer(pa)))) == pa)
	})
}
