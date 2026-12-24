package main

import "fmt"

// A key built from two or more UNTYPED constants with an operator of the bits (`optRead | optWrite`), as
// goccy/go-json's table of escapers is keyed: C# computes it as a nint, which the literal's index does not take as it
// is (CS1503). A key that is one constant, or a sum of one and a literal, stays as it was.
const (
	optRead = 1 << iota
	optWrite
	optExec
)

type mode struct{ name string }

var modes = [16]mode{
	0:                                {"none"},
	optRead:                          {"r"},
	optRead | optWrite:               {"rw"},
	optExec + 1:                      {"x+1"},
	optExec | optRead | optWrite:     {"rwx"},
	optExec << 1:                     {"x<<1"},
	optExec<<1 | optRead:             {"x<<1|r"},
	^-(optExec*2 + 3):                {"not"},
	(optExec | optRead) ^ optRead:    {"x"},
	(optRead | optWrite) + optExec*3: {"15"},
	11 + (optRead | optWrite):        {"14"},
	(optExec | 9):                    {"13"},
}

var modeNames = []string{optRead | optWrite: "rw", optExec: "x"}
var modeAnys = []any{optRead | optWrite: "rw", optExec: optRead | optWrite}
var modeGrid = [4][4]int{optRead | optWrite: {optRead | optWrite: 5}}
var modePtrs = []*mode{optRead | optWrite: {"pointer"}}
var modeBools = [...]bool{optRead | optExec: true}
var modeMap = map[int][]int{optRead | optWrite: {optRead | optWrite: 4}}

func combinedKeysArm() {
	const low = 1
	const next = 1 << 1
	const typed int = 2
	local := [8]string{next | low: "local", next | optExec: "mixed", typed | optRead | optExec: "typed"}

	fmt.Println(modes, len(modes))
	fmt.Printf("%q %v %v %v %v %v\n", modeNames, modeAnys, modeGrid, *modePtrs[3], modeBools, modeMap)
	fmt.Printf("%q\n", local)
}
