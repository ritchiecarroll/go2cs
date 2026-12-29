package main

import (
	"PromotedForeignDepth/lib"
	"fmt"
)

// lib.Case is embedded at two depths, beside a struct of lib that has the method nearer than either. The method is not exported, so
// the converter writes down which one Go calls, and go2cs-gen takes that and ranks nothing itself (J557).

type caseBelow struct{ lib.Case }

type caseBelowPointer struct{ *lib.Case }

type stamped struct {
	caseBelow
	lib.Case
	lib.Stamp
}

type stampedPointer struct {
	*caseBelowPointer
	lib.Case
	lib.Stamp
}

type waxed struct {
	caseBelow
	lib.Case
	*lib.Wax
}

type twoCases struct {
	caseBelow
	lib.Case
}

func recorded() {
	near := lib.Case{Box: lib.Box{Sealed: lib.Stamp{}}, Label: "near"}
	s := stamped{Case: near, Stamp: lib.Stamp{N: 1}}
	p := stampedPointer{Case: near}
	w := waxed{Case: near, Wax: &lib.Wax{N: 2}}
	t := twoCases{caseBelow: caseBelow{lib.Case{Box: lib.Box{Sealed: &lib.Wax{}}}}, Case: near}

	fmt.Println("ranked:", lib.SealOf(s), "|", lib.SealOf(&s), "|", lib.SealOf(p), "|", lib.SealOf(&p))
	fmt.Println(lib.SealOf(w), "|", lib.SealOf(&w), "|", w.N, "|", lib.SealOf(t), "|", lib.SealOf(&t))
	fmt.Println(lib.SealIn(s), "|", lib.SealIn(&p), "|", lib.SealIn(w), "|", lib.SealIn(t), "|", lib.SealAs(s), "|", lib.SealAs(&w))
	fmt.Println(s.Label, s.Open(), t.Open())
}
