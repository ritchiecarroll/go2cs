// A field found by its offset: which struct answers when two lie near each other, when one is embedded in another, in an
// array of structs, from a view of the first field, after other objects died; identity and map keys of such pointers.
package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

type inner struct{ x, y int32 }
type outer struct {
	a   int64
	in  inner
	b   string
	p   *int32
	arr [3]inner
}
type view struct {
	a   int64
	in  inner
	b   string
	p   *int32
	arr [3]inner
}
type pt struct{ x, y int64 }

type pointer struct{ p unsafe.Pointer }

func of(p unsafe.Pointer) pointer           { return pointer{p} }
func (p pointer) apply(off uintptr) pointer { return pointer{unsafe.Pointer(uintptr(p.p) + off)} }
func (p pointer) i32() *int32               { return (*int32)(p.p) }
func (p pointer) i64() *int64               { return (*int64)(p.p) }
func (p pointer) str() *string              { return (*string)(p.p) }

var (
	offIn  = unsafe.Offsetof(outer{}.in)
	offY   = unsafe.Offsetof(inner{}.y)
	offB   = unsafe.Offsetof(outer{}.b)
	offArr = unsafe.Offsetof(outer{}.arr)
	szIn   = unsafe.Sizeof(inner{})
	szPt   = unsafe.Sizeof(pt{})
	offPtY = unsafe.Offsetof(pt{}.y)
)

func mk(n int32) *outer {
	return &outer{a: int64(n), in: inner{n + 1, n + 2}, b: fmt.Sprint("s", n), arr: [3]inner{{n + 10, n + 11}, {n + 20, n + 21}, {n + 30, n + 31}}}
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

var keep []*outer

func main() {
	try("01 two structs made one after the other", func() {
		a, b := mk(100), mk(200)
		pa, pb := of(unsafe.Pointer(a)), of(unsafe.Pointer(b))
		fmt.Println("01 read", *pa.i64(), *pb.i64(), *pa.apply(offIn + offY).i32(), *pb.apply(offIn + offY).i32(), *pa.apply(offB).str(), *pb.apply(offB).str())
		*pa.apply(offIn + offY).i32() = 7
		*pb.apply(offB).str() = "changed"
		*pb.apply(offArr + 2*szIn + offY).i32() = 9
		fmt.Println("01 write", a.in.y, b.in.y, a.b, b.b, a.arr[2].y, b.arr[2].y)
		runtime.GC()
		fmt.Println("01 after a collection", *pa.apply(offIn + offY).i32(), *pb.apply(offIn + offY).i32(), *pb.apply(offArr + 2*szIn + offY).i32())
	})
	try("02 a struct inside another", func() {
		o := mk(300)
		byOuter := of(unsafe.Pointer(o)).apply(offIn + offY).i32()
		byInner := of(unsafe.Pointer(&o.in)).apply(offY).i32()
		byView := &(*inner)(unsafe.Pointer(&o.in)).y
		byAdd := (*int32)(unsafe.Add(unsafe.Pointer(o), offIn+offY))
		fmt.Println("02 identity", byOuter == &o.in.y, byInner == &o.in.y, byView == &o.in.y, byAdd == &o.in.y, byOuter == byInner, byOuter == &o.in.x)
		*byInner = 1
		*byAdd += 4
		fmt.Println("02 values", *byOuter, *byView, o.in.y, o.in.x)
		in := (*inner)(of(unsafe.Pointer(o)).apply(offIn).p)
		in.x = 77
		fmt.Println("02 the inner struct by its offset", o.in.x, in == &o.in, in.y)
	})
	try("03 an array of structs and its elements", func() {
		arr := new([4]pt)
		for i := range arr {
			arr[i] = pt{int64(i), int64(i * 10)}
		}
		base := of(unsafe.Pointer(arr))
		sum := int64(0)
		same := 0
		for i := range arr {
			p := base.apply(uintptr(i)*szPt + offPtY).i64()
			sum += *p
			if p == &arr[i].y {
				same++
			}
		}
		next := of(unsafe.Pointer(&arr[1])).apply(szPt).i64()
		*next = 55
		fmt.Println("03 array", sum, same, arr[2].x, next == &arr[2].x, base.i64() == &arr[0].x)
		s := make([]pt, 4)
		sb := of(unsafe.Pointer(&s[0]))
		*sb.apply(3*szPt + offPtY).i64() = 8
		fmt.Println("03 slice", s[3].y, sb.apply(2*szPt).i64() == &s[2].x, (*pt)(sb.apply(szPt).p) == &s[1])
		o := mk(400)
		e := of(unsafe.Pointer(o)).apply(offArr + 1*szIn + offY).i32()
		e2 := of(unsafe.Pointer(&o.arr)).apply(1*szIn + offY).i32()
		e3 := of(unsafe.Pointer(&o.arr[1])).apply(offY).i32()
		fmt.Println("03 array in a struct", *e, e == &o.arr[1].y, e2 == e, e3 == e)
	})
	try("04 a view of the first field and the struct itself", func() {
		o := mk(500)
		first := (*int64)(unsafe.Pointer(o))
		fmt.Println("04 first field", first == &o.a, *first)
		fromFirst := of(unsafe.Pointer(&o.a))
		fmt.Println("04 from the first field", *fromFirst.apply(offB).str(), fromFirst.apply(offIn+offY).i32() == &o.in.y)
		v := (*view)(unsafe.Pointer(o))
		v.in.y = 3
		fromView := of(unsafe.Pointer(v))
		fmt.Println("04 another type's view", o.in.y, *fromView.apply(offIn + offY).i32(), fromView.apply(offIn+offY).i32() == &o.in.y, unsafe.Pointer(v) == unsafe.Pointer(o))
		inFromX := (*inner)(unsafe.Pointer(&o.in.x))
		fmt.Println("04 inner from its first field", inFromX.y, inFromX == &o.in)
	})
	try("05 objects that died, and the walk asked again", func() {
		wrong := 0
		for i := 0; i < 20000; i++ {
			o := mk(int32(i))
			p := of(unsafe.Pointer(o)).apply(offIn + offY)
			if *p.i32() != int32(i)+2 {
				wrong++
			}
			*p.i32() = int32(i)
			if o.in.y != int32(i) {
				wrong++
			}
			if i%100 == 0 {
				keep = append(keep, o)
			}
			if i%2500 == 0 {
				runtime.GC()
			}
		}
		runtime.GC()
		for i, o := range keep {
			if *of(unsafe.Pointer(o)).apply(offIn + offY).i32() != int32(i*100) || *of(unsafe.Pointer(o)).apply(offB).str() != fmt.Sprint("s", i*100) {
				wrong++
			}
		}
		fmt.Println("05 wrong", wrong, len(keep))
	})
	try("06 identity and map keys", func() {
		a, b := mk(600), mk(700)
		byPtr := map[unsafe.Pointer]string{}
		byI32 := map[*int32]string{}
		byNum := map[uintptr]string{}
		for _, o := range []*outer{a, b} {
			p := of(unsafe.Pointer(o))
			byPtr[p.apply(offIn+offY).p] = o.b + ".y"
			byPtr[p.apply(offB).p] = o.b + ".b"
			byPtr[p.p] = o.b
			byI32[p.apply(offIn+offY).i32()] = o.b + ".y"
			byI32[p.apply(offArr+szIn).i32()] = o.b + ".arr1x"
			byNum[uintptr(p.apply(offIn+offY).p)] = o.b + ".y"
		}
		runtime.GC()
		fmt.Println("06 sizes", len(byPtr), len(byI32), len(byNum))
		fmt.Println("06 lookups", byPtr[unsafe.Pointer(&a.in.y)], byPtr[unsafe.Pointer(&b.b)], byPtr[unsafe.Pointer(b)], byPtr[unsafe.Pointer(&b.a)], byI32[&a.in.y], byI32[&b.arr[1].x], byI32[&a.in.x] == "")
		fmt.Println("06 numbers", byNum[uintptr(unsafe.Pointer(&a.in.y))], uintptr(unsafe.Pointer(&a.in.y))-uintptr(unsafe.Pointer(a)) == offIn+offY, uintptr(unsafe.Pointer(a)) != uintptr(unsafe.Pointer(b)))
		w1, w2 := of(unsafe.Pointer(a)).apply(offIn+offY).i32(), of(unsafe.Pointer(a)).apply(offIn+offY).i32()
		fmt.Println("06 two walks", w1 == w2, unsafe.Pointer(w1) == unsafe.Pointer(w2), w1 == of(unsafe.Pointer(b)).apply(offIn+offY).i32())
	})
	try("07 a short view that died before the number is used", func() {
		o := mk(800)
		n := uintptr(unsafe.Pointer(o)) + offIn + offY
		func() {
			v := (*view)(unsafe.Pointer(o))
			_ = v.in.x
		}()
		runtime.GC()
		runtime.GC()
		got := *(*int32)(unsafe.Pointer(n))
		p := of(unsafe.Pointer(o))
		func() {
			v := (*view)(p.p)
			_ = v.a
		}()
		runtime.GC()
		q := p.apply(offB)
		runtime.GC()
		fmt.Println("07", got, *q.str(), *p.apply(offIn).i32())
		runtime.KeepAlive(o)
	})
}
