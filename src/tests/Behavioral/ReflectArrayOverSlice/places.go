package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type half struct {
	A int64
	C [2]uint64
}

type keyed struct {
	K [4]int32
	D [3]uint16
}

type holder struct {
	H    int64
	Arr  [2]half
	Keys [3]keyed
	Mat  [3][2]int32
}

// moved reads and writes an array of a struct that lies over a slice's memory, or an array's, by a pointer that unsafe.Add
// computes. No pointer that reflect made is there yet.
func moved() {
	b, n, a := make([]byte, unsafe.Sizeof(holder{})), make([]int64, unsafe.Sizeof(holder{})/8+1), new([64]uint32)
	for _, x := range []*holder{(*holder)(unsafe.Pointer(&b[0])), (*holder)(unsafe.Pointer(&n[0])), (*holder)(unsafe.Pointer(a)), new(holder)} {
		x.Arr[1].C[1] = 7
		o := unsafe.Offsetof(x.Arr) + unsafe.Sizeof(half{}) + unsafe.Offsetof(x.Arr[1].C)
		p := (*[2]uint64)(unsafe.Add(unsafe.Pointer(x), o))
		q := (*[4]uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(x)) + o))
		p[0]++
		q[3]++
		fmt.Println(*p, *q, x.Arr[1], unsafe.Pointer(p) == unsafe.Pointer(q))
	}
}

// places has one place of a struct named by every kind of pointer a program makes of it: by reflect, by unsafe.Add, by a number
// it kept, by the address of the first element. All are equal, find each other in a map, and have one number.
func places() {
	b := make([]byte, 2*unsafe.Sizeof(holder{}))
	w := make([]uint64, unsafe.Sizeof(holder{})/8+1)
	for _, x := range []*holder{new(holder), (*holder)(unsafe.Pointer(&b[unsafe.Sizeof(holder{})])), (*holder)(unsafe.Pointer(&w[0]))} {
		v := reflect.ValueOf(x).Elem()
		n := uintptr(unsafe.Pointer(x))

		c, o := v.Field(1).Index(1).Field(1), unsafe.Offsetof(x.Arr)+unsafe.Sizeof(half{})+unsafe.Offsetof(x.Arr[1].C)
		p, q := c.Addr().Interface().(*[2]uint64), (*[2]uint64)(unsafe.Add(unsafe.Pointer(x), o))
		same("array", c, p == q && any(p) == any(q) && map[*[2]uint64]int{p: 1}[q] == 1, unsafe.Pointer(p), unsafe.Pointer(q), unsafe.Pointer(n+o),
			unsafe.Add(unsafe.Pointer(x), o), unsafe.Pointer(&p[0]), unsafe.Pointer(&q[0]), unsafe.Pointer((*uint64)(unsafe.Pointer(n+o))))

		k, o := v.Field(2).Index(2).Field(0), unsafe.Offsetof(x.Keys)+2*unsafe.Sizeof(keyed{})
		r, s := k.Addr().Interface().(*[4]int32), (*[4]int32)(unsafe.Pointer(n+o))
		same("first field", k, r == s && any(r) == any(s) && map[any]int{r: 1}[s] == 1, unsafe.Pointer(r), unsafe.Pointer(s), unsafe.Pointer(n+o),
			unsafe.Add(unsafe.Pointer(x), o), unsafe.Pointer(&r[0]), unsafe.Pointer(&s[0]), unsafe.Pointer((*[3]int32)(unsafe.Add(unsafe.Pointer(x), o))))

		m, o := v.Field(3).Index(1), unsafe.Offsetof(x.Mat)+8
		t, u := m.Addr().Interface().(*[2]int32), (*[2]int32)(unsafe.Pointer(n+o))
		same("row", m, t == u && any(t) == any(u) && map[*[2]int32]int{u: 1}[t] == 1, unsafe.Pointer(t), unsafe.Pointer(u), unsafe.Pointer(n+o),
			unsafe.Add(unsafe.Pointer(x), o), unsafe.Pointer(&t[0]), unsafe.Pointer(&u[0]), unsafe.Pointer((*int32)(unsafe.Pointer(n+o))))

		p[1], q[0], r[3], s[0], t[1], u[0] = 1, 2, 3, 4, 5, 6
		fmt.Println(*x)
	}
}

func same(name string, v reflect.Value, typed bool, ps ...unsafe.Pointer) {
	ps = append(ps, v.Addr().UnsafePointer(), v.Index(0).Addr().UnsafePointer(), unsafe.Pointer(v.UnsafeAddr()))
	wrong := 0
	for i, p := range ps {
		for j, q := range ps {
			if p != q || (map[unsafe.Pointer]int{p: 1})[q] != 1 || uintptr(p) != uintptr(q) {
				fmt.Println(name, i, j, p == q, (map[unsafe.Pointer]int{p: 1})[q], uintptr(p) == uintptr(q))
				wrong++
			}
		}
	}
	fmt.Println(name, typed, len(ps), wrong)
}

type winch struct {
	N int32
	B uint8
}

type locker struct {
	Winches [4]winch
	Last    int16
}

// crewed holds a map, so its pointers have no address of their own here. Its array does.
type crewed struct {
	Crew map[string]int
	N    int64
	locker
}

// crew names a field of an element of an array in a struct that holds a map, by the element and by unsafe.Add, after the
// program took that place's number once. They are equal and have one number.
func crew() {
	b := new(crewed)
	number := uintptr(unsafe.Pointer((*int32)(unsafe.Add(unsafe.Pointer(b), 24))))
	cast := &(*[4]winch)(unsafe.Pointer(&b.locker))[1].N
	added := (*int32)(unsafe.Add(unsafe.Pointer(b), 24))
	back := (*int32)(unsafe.Add(unsafe.Pointer(&b.locker.Last), -24))
	*cast = 7
	fmt.Println("crew", number != 0, cast == added, cast == back, added == back, unsafe.Pointer(cast) == unsafe.Pointer(added),
		uintptr(unsafe.Pointer(cast)) == uintptr(unsafe.Pointer(added)), *added, *back)
}
