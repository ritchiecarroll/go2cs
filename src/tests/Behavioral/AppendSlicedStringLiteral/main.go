// AppendSlicedStringLiteral guards append's spread of a SLICED string constant,
// `append(dst, "lit"[i:j]...)`, beside its siblings: a sliced string variable, a
// sliced constant NAME, copy from a sliced literal, and string and []byte
// conversions of one. A sliced literal renders as a byte span, which carries no
// spread member, so the spread passes the span itself (go-sql-driver/mysql's
// appendMicrosecs: `append(dst, ".000000"[:decimals+1]...)`). So does a literal
// in parentheses, one joined of several, one sliced twice, and one that waits in
// a temporary for Go's order of evaluation.
package main

import "fmt"

const frac = ".000000"

const bytesLit = "\xff\x00ab"

// Bytes is a named slice type whose core type is []byte, so append takes a
// string spread into it. ([]B for a named element type B byte does not: Go
// refuses a string spread there.)
type Bytes []byte

func appendMicrosecs(dst []byte, decimals int) []byte {
	if decimals <= 0 {
		return dst
	}

	return append(dst, ".000000"[:decimals+1]...)
}

func main() {
	n := 3
	s := "hello"

	var dst []byte

	dst = append(dst, ".000000"[:n+1]...)
	fmt.Printf("literal low-high: %q\n", dst)

	dst = append(dst[:0], "abcdef"[2:4]...)
	fmt.Printf("literal const bounds: %q\n", dst)

	dst = append(dst[:0], ("xyz"[1:])...)
	fmt.Printf("parenthesized: %q\n", dst)

	dst = append(dst[:0], "héllo"[1:3]...)
	fmt.Printf("multi-byte: %q\n", dst)

	dst = append(dst[:0], "\xff\x00ab"[1:]...)
	fmt.Printf("byte escape: %q\n", dst)

	dst = append(dst[:0], s[1:]...)
	fmt.Printf("variable: %q\n", dst)

	dst = append(dst[:0], frac[:n]...)
	fmt.Printf("const name: %q\n", dst)

	dst = append(dst[:0], bytesLit[2:]...)
	fmt.Printf("const name escape: %q\n", dst)

	for d := 0; d <= 6; d += 3 {
		fmt.Printf("micros %d: %q\n", d, appendMicrosecs([]byte("12:34:56"), d))
	}

	var named Bytes
	named = append(named, "named"[1:4]...)
	named = append(named, frac[:2]...)
	fmt.Printf("named slice: %q %d\n", []byte(named), len(named))

	b := make([]byte, 4)
	c := copy(b, "wxyz"[1:])
	fmt.Printf("copy: %d %q\n", c, b)

	t := string("qrstuv"[n:])
	u := []byte("klmno"[:n])
	fmt.Printf("conversions: %q %q\n", t, u)

	empty := append([]byte(nil), "abc"[n:]...)
	fmt.Printf("empty: %d %v\n", len(empty), empty == nil)

	joined()
}

type counter struct{ b []byte }

func (c *counter) String() string {
	c.b = append(c.b, 'x')

	return string(c.b)
}

func one(n int) int { return n }

func joined() {
	b := []byte(">")

	b = append(b, ("ab" + "cd")[:one(3)]...)
	b = append(b, ("par")[one(1):]...)
	b = append(b, "twice-sliced"[one(1):][:one(4)]...)
	b = append(b, ("q\"u8[" + ") + (")[one(1):]...)
	b = append(b, ("ab" + "\xff")[one(1):]...)
	b = append(b, (frac + "-tail")[one(6):]...)
	fmt.Printf("joined: %q\n", b)

	c := &counter{b: []byte("cc")}
	held := string(append([]byte(c.String()), "quote"[:len(c.b)]...)) + c.String()
	fmt.Printf("held: %q\n", held)

	defer func() { fmt.Println("past the end:", recover()) }()
	b = append(b, ("ab" + "cd")[:one(9)]...)
	fmt.Println("not reached", len(b))
}
