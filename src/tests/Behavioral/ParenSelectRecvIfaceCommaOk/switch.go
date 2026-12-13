package main

import "fmt"

// A converted tuple assignment numbers its temps from the file's counter, which a type switch's
// binding-less interface labels share: `case {} ᴛ<n> when ...` declares ᴛ<n> for the whole section.

func mkStr() (*str, bool) { s := str("m"); return &s, true }

// The file's first conversion sits in a multi-label section whose label temps are ᴛ0 and ᴛ1.
func firstInFile(x any) {
	var st fmt.Stringer
	var ok bool

	switch x.(type) {
	case fmt.Stringer, error:
		st, ok = mkStr()
		fmt.Println("T0", st, ok)
	}
}

// The counter stands at 6 after this spread, when it numbers from the file alone.
func spreadFirst() { fmt.Println(g()) }

// The assignment sits inside a section whose enclosing pattern temps are ᴛ5 and ᴛ6.
func insideSection(x, y any) {
	var st fmt.Stringer
	var ok bool

	switch x.(type) {
	case int, string, bool, float64, uint:
		switch y.(type) {
		case fmt.Stringer, error:
			st, ok = mkStr()
			fmt.Println("T1", st, ok)
		}
	}
}

// The assignment sits at function level, and a later nested section declares ᴛ6 and ᴛ7.
func beforeSection(x, y any) {
	var st fmt.Stringer
	var ok bool

	st, ok = mkStr()
	fmt.Println("T2", st, ok)

	switch x.(type) {
	case int, string, bool, float64, uint, int8:
		switch y.(type) {
		case fmt.Stringer, error:
			fmt.Println("T3")
		}
	}
}

func switchArms() {
	firstInFile(str("f"))
	spreadFirst()
	insideSection(1, str("t"))
	beforeSection(1, str("t"))
}
