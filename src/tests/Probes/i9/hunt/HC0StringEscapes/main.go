package main

import "fmt"

func main() {
	for _, s := range []string{"\x01a", "\x7fab", "\x00abc", "\x41BC", "éa", "\001a", "\t\v\f\r", "\a\b", "\\x41", "a\"b'c"} {
		fmt.Printf("%q %d\n", s, len(s))
	}
	raw := []string{`é`, `\x41`, `\n`, `a"b`, `\\`, "line1\nline2", `tab	tab`}
	for _, s := range raw {
		fmt.Printf("%q %d\n", s, len(s))
	}
	fmt.Printf("%q %d\n", " x", len(" x"))
	fmt.Printf("%q %d\n", "\u0085x", len("\u0085x"))
	r := '\x7f'
	r2 := 'é'
	r3 := '\''
	fmt.Println(r, r2, r3, '\000', '\377')
}
