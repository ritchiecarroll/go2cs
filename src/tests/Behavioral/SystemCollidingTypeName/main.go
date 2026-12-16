// Regression test: a Go package declares a type whose name collides with a top-level C# `System`
// type (`ValueType` — like internal/profile's `ValueType`, go/ast's `Object`, bytes' `Buffer`).
//
// The type implements a local interface (emitting `[assembly: GoImplement<ValueType, message>]`) and
// is used through a pointer (emitting `[assembly: GoImplicitConv<ValueType, ж<ValueType>>(...)]`).
// Those assembly attributes sit at FILE scope, where both `using System;` and
// `using static go.<pkg>_package;` are active, so a BARE `ValueType` is ambiguous between
// System.ValueType and the package type — CS0104. The converter must root the local reference at the
// package class (`go.main_package.ValueType`) so it resolves unambiguously.
package main

import "fmt"

type ValueType struct{ unit string }

func (v ValueType) describe() string { return v.unit }

type message interface{ describe() string }

func show(m message) { fmt.Println(m.describe()) }

// Int32 is named like System.Int32 (internal/runtime/atomic's shape). Its method takes a field's address, so
// package_info.cs records a field-access attribute naming the type at file scope, beside `using System;`.
type Int32 struct{ v int32 }

func (x *Int32) Add(d int32) *int32 {
	x.v += d
	return &x.v
}

// Vector and Complex are named like System.Numerics.Vector and System.Numerics.Complex (go-redis v9's
// `Vector`, gogo/protobuf's `Complex`). The csproj template imports `System.Numerics` as a GLOBAL using,
// so at file scope a bare reference to either is ambiguous with the System.Numerics type: CS0104.
type Vector []float32

func (v Vector) describe() string { return fmt.Sprint("vector of ", len(v)) }

type Complex struct{ re, im float64 }

func (c *Complex) describe() string { return fmt.Sprint(c.re, "+", c.im, "i") }

// HashCode and DayOfWeek are named like System.HashCode and System.DayOfWeek, two names outside the hand-picked
// sample the System half of the converter's set used to be. That set is now the namespace's whole public surface.
type HashCode int

func (h HashCode) describe() string { return fmt.Sprint("hash ", int(h)) }

type DayOfWeek int

func (d *DayOfWeek) describe() string { return fmt.Sprint("day ", int(*d)) }

func main() {
	// Value used as the interface — emits GoImplement<ValueType, message>.
	var m message = ValueType{unit: "cpu in nanoseconds"}
	show(m)

	// Pointer used as the interface (value-receiver method set) — emits the pointer-indirect
	// GoImplicitConv<ValueType, ж<ValueType>>.
	v := ValueType{unit: "heap in bytes"}
	var mp message = &v
	show(mp)
	fmt.Println(mp.describe())

	show(ValueType{unit: "v1.4"})

	var counter Int32
	p := counter.Add(5)
	*p += 1
	fmt.Println(counter.v)
	fmt.Println(*counter.Add(36))

	show(Vector{1, 2, 3})
	show(&Complex{re: 1.5, im: -2})

	show(HashCode(42))
	day := DayOfWeek(3)
	show(&day)
}
