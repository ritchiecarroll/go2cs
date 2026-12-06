// ByteSeqTypeParamConversion: a string or a []byte converted to a type parameter of the string-or-bytes union,
// T(s) and T(b) with T string | []byte (charmbracelet/x/ansi's FirstGraphemeCluster, which lipgloss and bubbletea
// call). Go copies a string into a []byte and a []byte into a string, and a []byte into []byte is the same slice.
package main

import "fmt"

// x/ansi's shape: an exact union, both sides converted to T inside a type switch.
func split[T string | []byte](b T) (T, T) {
	switch b := any(b).(type) {
	case string:
		return T(b[:1]), T(b[1:])
	case []byte:
		return T(b[:1]), T(b[1:])
	}
	panic("unreachable")
}

// A tilde union admits a defined string type argument.
type Text interface{ ~string | ~[]byte }

type Label string

type Raw []byte

func fromString[T Text](s string) T { return T(s) }

func fromBytes[T Text](b []byte) T { return T(b) }

func constant[T Text]() T { return T("const") }

func fromLabel[T Text](l Label) T { return T(l) }

func fromRaw[T string | []byte](r Raw) T { return T(r) }

func main() {
	h, r := split("xyz")
	fmt.Println(h, r)

	hb, rb := split([]byte("uvw"))
	fmt.Println(string(hb), string(rb))

	// A []byte converted to []byte is the same slice: a write through the result shows in the source.
	src := []byte("abc")
	same := fromBytes[[]byte](src)
	same[0] = 'z'
	fmt.Println(string(src), string(same))

	// A string converted to []byte is a copy.
	s := "def"
	cp := fromString[[]byte](s)
	cp[0] = 'q'
	fmt.Println(s, string(cp))

	// A []byte converted to string is a copy.
	b := []byte("ghi")
	str := fromBytes[string](b)
	b[0] = 'G'
	fmt.Println(str, string(b))

	fmt.Println(fromString[Label]("label"), fromBytes[Label]([]byte("bytes")), constant[string](), string(constant[[]byte]()))
	fmt.Println(fromLabel[string]("named"), string(fromLabel[[]byte]("named")), fromRaw[string](Raw("raw")), string(fromRaw[[]byte](Raw("raw"))))

	// A defined []byte type argument: a string converts into it as a copy, a []byte as the same slice.
	rawSrc := []byte("raw-b")
	rawSame := fromBytes[Raw](rawSrc)
	rawSame[0] = 'R'
	fmt.Println(string(fromString[Raw]("raw-s")), string(rawSame), string(rawSrc), string(constant[Raw]()), string(fromLabel[Raw]("lr")))
}
