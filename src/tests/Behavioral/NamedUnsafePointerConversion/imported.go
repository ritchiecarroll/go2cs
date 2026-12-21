package main

// This file does not import unsafe, and names no value of spl.Ptr's type as a call's only argument: Go converts
// a pointer to another package's defined type over unsafe.Pointer without either. Every spl call here takes two
// arguments, and ptrTo returns the conversion, so no other route has a reason to name unsafe.Pointer.

import (
	"fmt"

	spl "go/namedunsafeptr"
)

func ptrTo(c *int) spl.Ptr { return spl.Ptr(c) }

func importedArm() {
	n := 41
	fmt.Println("imported", spl.ReadInt(spl.Ptr(&n), 0), spl.ReadInt(ptrTo(&n), 1))

	// Retention through the imported type: spl holds the only reference to what it points at.
	m, k := new(int), new(int)
	*m, *k = 7, 9
	spl.Keep(0, spl.Ptr(m))
	spl.Keep(1, ptrTo(k))
	m, k = nil, nil
	churn()
	fmt.Println("imported retained", spl.ReadKept(0), spl.ReadKept(1), m == nil, k == nil)

	// Another package's defined pointer types as the operand: one over an unexported element, one over a type from a
	// package this file does not import.
	fp, fr := spl.NewP(5), spl.NewR("abc")
	sp, sr := spl.Ptr(fp), spl.Ptr(fr)
	fmt.Println("imported foreign", spl.GetP(spl.P(sp)), spl.LenR(spl.R(sr)))
}
