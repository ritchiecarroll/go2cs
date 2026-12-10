package main

import "fmt"

// A converted tuple assignment numbers its temps from the file's counter, which a type switch's
// binding-less interface labels share: `case {} ᴛ<n> when ...` declares ᴛ<n> for the whole section.
// The counter starts at 2 here, after the spread in spreadFirst.

func mkStr() (*str, bool) { s := str("m"); return &s, true }

func spreadFirst() { fmt.Println(g()) }

// The assignment sits inside a section whose enclosing pattern temps are ᴛ3 and ᴛ4.
func insideSection(x, y any) {
	var st fmt.Stringer
	var ok bool

	switch x.(type) {
	case int, string, bool:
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
	spreadFirst()
	insideSection(1, str("t"))
	beforeSection(1, str("t"))
}
