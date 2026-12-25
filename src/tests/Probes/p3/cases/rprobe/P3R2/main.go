package main

import (
	"fmt"
	"reflect"

	"go2cs/P3R2/lib"
)

type A[T any] int
type B[T any] int
type P int
type Q int
type AS[T any] string
type BS[T any] string
type AL[T any] []T
type BL[T any] []T
type ASt[T any] struct{ V T }
type BSt[T any] struct{ V T }
type AF[T any] float64
type U8[T any] uint8

func (a A[T]) Twice() A[T] { return a * 2 }
func (p P) Inc() P         { return p + 1 }

func conv[T any](b B[T]) A[T] { return A[T](b) }

func cv[T, U ~int](t T) U { return U(t) }

func show(label string, v any) { fmt.Printf("%s %T %v\n", label, v, v) }

func main() {
	a := A[int](B[int](3))
	show("s1", a)
	show("s2", B[string](A[string](4)))
	show("s3", A[string](A[int](5)))
	show("s4", P(A[int](6)))
	show("s5", A[int](P(7)))
	show("s6", Q(P(8)))
	show("s7", conv(B[int](9)))
	show("s8", A[int](B[int](3)).Twice())
	show("s9", P(A[int](6)).Inc())
	pa := &a
	pb := (*B[int])(pa)
	*pb = 11
	show("p1", a)
	pp := (*P)(pa)
	*pp = 12
	show("p2", a)
	pl := (*lib.ID[int])(pa)
	*pl = 13
	show("p3", a)
	show("p4", *pb+B[int](*pp)+B[int](*pl))
	show("f1", P(lib.ID[int](14)))
	show("f2", lib.ID[int](P(15)))
	show("f3", lib.Plain(A[int](16)))
	show("f4", A[int](lib.Plain(17)))
	show("f5", lib.ID[int](A[int](18)).Next())
	show("f6", A[string](lib.UID[string](19)))
	show("n1", AF[int](A[int](18)))
	af := AF[int](19.9)
	w := A[int](300)
	lf := lib.F[int](2.5)
	show("n2", A[int](af))
	show("n3", U8[int](w))
	show("n4", lib.F[int](A[int](3)))
	show("n5", A[int](lf))
	show("t1", AS[int](BS[int]("s")))
	show("t2", lib.S[int](AS[int]("t")))
	show("t3", AS[int](lib.S[int]("u")))
	show("l1", AL[int](BL[int]{1, 2}))
	show("l2", lib.L[int](AL[int]{3}))
	show("l3", AL[int](lib.L[int]{4}))
	show("r1", ASt[int](BSt[int]{5}))
	show("r2", lib.St[int](ASt[int]{6}))
	show("r3", ASt[int](lib.St[int]{7}))
	const c lib.ID[int] = 20
	show("c1", P(c))
	show("c2", A[string](c))
	show("e1", P(A[int](21))+1)
	show("e2", []P{P(A[int](22))})
	show("e3", map[P]A[int]{P(A[int](1)): A[int](P(2))})
	show("e4", any(P(A[int](1))).(P))
	show("g1", cv[A[int], P](A[int](26)))
	show("g2", cv[P, lib.ID[string]](27))
	show("v1", reflect.ValueOf(A[int](23)).Convert(reflect.TypeOf(P(0))).Interface())
	show("v2", reflect.ValueOf(P(24)).Convert(reflect.TypeOf(lib.ID[int](0))).Interface())
	show("v3", reflect.ValueOf(Q(25)).Convert(reflect.TypeOf(P(0))).Interface())
	show("v4", reflect.ValueOf(A[int](26)).Convert(reflect.TypeOf(B[int](0))).Interface())
	show("v5", reflect.TypeOf(A[int](0)).ConvertibleTo(reflect.TypeOf(lib.ID[string](0))))
}
