package main

import "fmt"

// The if-init fold reads its operand and its condition with its own literal scanner
// (initScopeOperations.skipLiteral).

type rec struct {
	name string
	n    int
}

func get(s string) rec { return rec{s, len(s)} }

type N int

func nn(s string) N { return N(len(s)) }

func foldCondVar(s string, k int, y bool) int {
	if k > 5 {
		return 1
	} else if v := get(s); v.name == `\` || y {
		return v.n
	}
	return 0
}

func foldCondReg(s string, k int, y bool) int {
	if k > 5 {
		return 1
	} else if v := get(s); v.name == "\\" || y {
		return v.n
	}
	return 0
}

func foldLeadVar(s string, k int) N {
	if k > 5 {
		return 1
	} else if v := nn(`\`) + nn(s); v > 1 {
		return v
	}
	return 0
}

func foldLeadReg(s string, k int) N {
	if k > 5 {
		return 1
	} else if v := nn("\\") + nn(s); v > 1 {
		return v
	}
	return 0
}

func main() {
	fmt.Println(foldCondVar(`\`, 1, false), foldCondVar("ab", 1, true), foldCondVar("ab", 1, false), foldCondVar("ab", 9, false))
	fmt.Println(foldCondReg(`\`, 1, false), foldCondReg("ab", 1, true), foldCondReg("ab", 1, false))
	fmt.Println(foldLeadVar("a", 1), foldLeadVar("", 1), foldLeadVar("a", 9))
	fmt.Println(foldLeadReg("a", 1), foldLeadReg("", 1))
}
