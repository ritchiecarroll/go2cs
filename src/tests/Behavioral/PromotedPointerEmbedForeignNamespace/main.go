// Promoted-pointer-embed guard: an interface satisfied by methods promoted
// through an embedded POINTER to a type whose package's C# namespace the
// adapter cannot see (go.go for "go/ptrembedns", go.crypto for "crypto/sha3")
// needs that namespace imported (go2cs-gen WithEmbedNamespaces, train 30):
// extension syntax does not bind with only `using go;` in scope (CS1929). Covers a single
// pointer embed, several pointer embeds, value-receiver members that write
// through the embedded value, and the two shapes that already worked: a value
// embed and a pointer embed whose namespace is visible (bufio).
package main

import (
	"bufio"
	"crypto/sha3"
	"fmt"
	"strings"

	"go/ptrembedns"
)

type tally interface {
	Bump(n int)
	Rename(s string)
	Total() int
	Stamp(n int)
	Name() string
}

// Single pointer embed of a type in a namespace the adapter cannot see.
type single struct {
	*ptrembedns.Counter
	tag string
}

type meter interface {
	Bump(n int)
	Raise(n int)
	Total() int
	Level() int
	Stamp(n int)
	Mark(n int)
}

// Several pointer embeds of types in a namespace the adapter cannot see.
type dual struct {
	*ptrembedns.Counter
	*ptrembedns.Gauge
}

// Value embed of the same type: this shape already worked.
type valued struct {
	ptrembedns.Counter
}

type sponge interface {
	Reset()
	BlockSize() int
	Write(p []byte) (int, error)
}

// The x/crypto shakeWrapper shape: a pointer embed of crypto/sha3's SHAKE.
type shake struct {
	*sha3.SHAKE
	outputLen int
}

type byteReader interface {
	ReadByte() (byte, error)
}

// Pointer embed whose namespace is visible: this shape already worked.
type reader struct {
	*bufio.Reader
}

func main() {
	s := &single{ptrembedns.NewCounter("one"), "s"}
	var t tally = s
	t.Bump(3)
	t.Stamp(7)
	t.Rename("uno")
	fmt.Println("single", t.Total(), t.Name(), s.Total(), s.Name(), s.tag)

	d := &dual{ptrembedns.NewCounter("two"), ptrembedns.NewGauge()}
	var m meter = d
	m.Bump(4)
	m.Raise(5)
	m.Stamp(2)
	m.Mark(9)
	fmt.Println("dual", m.Total(), m.Level(), d.Total(), d.Level())

	v := &valued{*ptrembedns.NewCounter("three")}
	var vt tally = v
	vt.Bump(6)
	vt.Stamp(1)
	vt.Rename("tres")
	fmt.Println("valued", vt.Total(), vt.Name(), v.Total(), v.Name())

	var sp sponge = &shake{sha3.NewSHAKE128(), 32}
	sp.Write([]byte("abc"))
	fmt.Println("shake", sp.BlockSize())
	sp.Reset()
	sp.Write([]byte("abc"))
	out := make([]byte, 8)
	sp.(*shake).Read(out)
	fmt.Printf("shake %x\n", out)

	var br byteReader = reader{bufio.NewReader(strings.NewReader("hi"))}
	b, _ := br.ReadByte()
	fmt.Println("reader", string(b))
}
