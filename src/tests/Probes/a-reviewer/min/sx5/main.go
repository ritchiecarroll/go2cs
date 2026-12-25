// A source file with a byte order mark and CRLF line ends: Go drops every carriage return from a raw string.
package main

import "fmt"

const doc = `first
second
	third\n
`

var table = map[string]string{
	"a": `x
y`,
	"b": "plain",
}

/* a general comment
   over two lines */
func main() {
	raw := `one
two`
	crInside := `ab`
	fmt.Printf("01 %q %d\n", doc, len(doc))
	fmt.Printf("02 %q %d\n", raw, len(raw))
	fmt.Printf("03 %q %d\n", table["a"], len(table["a"]))
	fmt.Printf("04 %q %d\n", crInside, len(crInside))
	fmt.Printf("05 %q\n", "escaped\r\n")
	s := "a" + // a comment before the line end
		"b"
	fmt.Println("06", s, len(`
`))
}
