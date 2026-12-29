package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type First struct{ F float32 }

type Zero struct {
	N int16
	Z [0]int64
	E [2][0]int32
	A [3]First
	T struct {
		A [2][2]uint16
		B int8
	}
}

type Zero2 Zero

func store[T any](p *T, v T)          { *p = v }
func second[A ~[4]uint16](a *A)       { (*a)[1] = 71 }
func same[T any](p *T) *T             { return p }
func (f *First) Double()              { f.F *= 2 }
func made(x *S) Sum                   { return x.D }
func field(x *S, i int) reflect.Value { return reflect.ValueOf(x).Elem().Field(i) }
func tryZero(n string, f func(z *Zero) any) {
	order++
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(order, n, "panic:", e)
		}
	}()
	z := &Zero{N: 2, A: [3]First{{1}, {2}, {3}}}
	z.T.A[1] = [2]uint16{3, 4}
	r := f(z)
	fmt.Println(order, n, r, "|", *z)
}

func places() {
	try("NewAt of a defined array", func(x *S) any {
		reflect.NewAt(reflect.TypeFor[Sum](), unsafe.Pointer(&x.D)).Elem().Index(1).SetUint(66)
		return x.D[1]
	})
	try("NewAt of an array", func(x *S) any {
		reflect.NewAt(reflect.TypeFor[[4]uint16](), unsafe.Pointer(&x.U)).Elem().Index(1).SetUint(66)
		return x.U[1]
	})
	try("UnsafeAddr", func(x *S) any {
		p := (*[4]uint16)(unsafe.Pointer(field(x, 1).UnsafeAddr()))
		p[2] = 44
		d := (*Sum)(unsafe.Pointer(field(x, 2).UnsafeAddr()))
		d[2] = 45
		return fmt.Sprint(p == &x.U, d == &x.D)
	})
	try("UnsafePointer", func(x *S) any {
		p := (*[2][3]uint8)(field(x, 4).Addr().UnsafePointer())
		p[1][1] = 46
		return &p[1][2] == &x.Q[1][2]
	})
	try("defined to unnamed pointer", func(x *S) any {
		p := (*[8]byte)(&x.D)
		p[3] = 47
		q := (*Sum)(p)
		q[4] = 48
		return q == &x.D
	})
	try("Addr Convert", func(x *S) any {
		p := field(x, 2).Addr().Convert(reflect.TypeFor[*[8]byte]()).Interface().(*[8]byte)
		p[5] = 49
		return x.D[5]
	})
	try("Slice Convert", func(x *S) any {
		p := field(x, 1).Slice(1, 4).Convert(reflect.TypeFor[*[2]uint16]()).Interface().(*[2]uint16)
		p[1] = 50
		return x.U[2]
	})
	try("MakeSlice", func(x *S) any {
		v := reflect.New(reflect.TypeFor[[]S]()).Elem()
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		v.Index(0).Set(reflect.ValueOf(*x))
		s := v.Interface().([]S)
		s[0].U[0] = 51
		v.Grow(3)
		v.Index(0).Field(1).Index(1).SetUint(52)
		return fmt.Sprint(s[0].U, v.Index(0).Field(1))
	})
	try("slice too short", func(x *S) any { i := 9; return x.D[:i] })
	try("generic store", func(x *S) any {
		store(&x.D, Sum{5})
		store(&x.U, [4]uint16{3, 4})
		store(&x.F[1].X, [3]int32{6})
		store(&x.D[1], 6)
		return same(&x.U) == &x.U
	})
	try("generic constraint", func(x *S) any { second(&x.U); return nil })
	try("select receive", func(x *S) any {
		c := make(chan Sum, 1)
		c <- Sum{1, 2}
		select {
		case x.D = <-c:
		}
		return nil
	})
	try("switch on it", func(x *S) any {
		switch x.D {
		case made(fresh()):
			return "same"
		}
		return "other"
	})
	fmt.Println(*(*int16)(unsafe.Pointer(&Zero{N: 7})), unsafe.Sizeof(Zero{}), unsafe.Offsetof(Zero{}.A), unsafe.Offsetof(Zero{}.T))
	tryZero("no elements", func(z *Zero) any {
		a := z.Z
		z.Z = [0]int64{}
		return fmt.Sprint(z.Z == a, len(z.E), z.E == [2][0]int32{}, z.Z)
	})
	tryZero("defined struct", func(z *Zero) any {
		y := Zero2(*z)
		y.A[0].F = 9
		(*Zero2)(z).A[1].F = 8
		return y.A
	})
	tryZero("first field", func(z *Zero) any {
		p := (*First)(unsafe.Pointer(&z.A[2].F))
		q := (*First)(unsafe.Add(unsafe.Pointer(&z.A[0]), 8))
		p.F = 5
		q.Double()
		return fmt.Sprint(p == q, p == &z.A[2], q == &z.A[2], map[*First]int{p: 1}[q], z.A[2].F)
	})
	tryZero("unnamed struct", func(z *Zero) any {
		u := &z.T
		u.A[1][1] = 12
		u.B = 13
		t := z.T
		t.A[0][0] = 14
		p := &u.A[0]
		p[1] = 15
		return fmt.Sprint(t, u.A == z.T.A)
	})
}
