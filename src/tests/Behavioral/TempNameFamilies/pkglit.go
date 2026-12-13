package main

import "fmt"

// F9: a package-level func literal, the file's first conversion, whose type switch's label temps are ᴛ0, ᴛ1.
var pkgLit = func(x any) {
	var st fmt.Stringer
	var ok bool

	switch x.(type) {
	case fmt.Stringer, error:
		st, ok = mkStr()
		fmt.Println("F9", st, ok)
	}
}

func third() {
	pkgLit(str("t"))
}
