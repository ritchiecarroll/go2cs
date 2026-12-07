// Go 1.20 slice-to-array conversion, T(s), and Go 1.17 slice-to-array-pointer conversion, (*T)(s), where T
// is a DEFINED array type (golang.org/x/net quic: statelessResetToken(p.statelessResetToken) over a
// [16]byte). The value form copies; the pointer form shares the slice's storage in both directions.
package main

import "fmt"

const tokenLen = 4

type token [tokenLen]byte

func (t token) sum() int {
	n := 0
	for _, b := range t {
		n += int(b)
	}
	return n
}

func (t *token) set(i int, b byte) { t[i] = b }

type elem int32

type pair [2]elem

type params struct{ resetToken []byte }

type bytesT []byte

type plain = [4]byte

func valueOf(s []byte) (t token, err any) {
	defer func() { err = recover() }()
	t = token(s)
	return
}

func pointerOf(s []byte) (p *token, err any) {
	defer func() { err = recover() }()
	p = (*token)(s)
	return
}

func main() {
	// The value form COPIES: neither side sees the other's later writes.
	s := []byte{1, 2, 3, 4, 5}
	t := token(s)
	s[0] = 9
	t[1] = 8
	fmt.Println("value:", t, s)

	// The quic shape: a []byte struct field converted to a defined array.
	p := params{resetToken: []byte("abcd")}
	tok := token(p.resetToken)
	fmt.Println("field:", tok, string(tok[:]))

	// A converted value as a map key and as a method receiver.
	m := map[token]int{tok: 1}
	fmt.Println("key:", m[token([]byte("abcd"))], token(s).sum())

	// A defined slice type as the source, and a defined element type.
	fmt.Println("named source:", token(bytesT{5, 6, 7, 8}))
	fmt.Println("named elem:", pair([]elem{10, 20, 30}))

	// The pointer form ALIASES: a write through the pointer is seen in s, a write to s is seen through it.
	w := []byte{1, 2, 3, 4, 5}
	tp := (*token)(w)
	tp[1] = 7
	w[2] = 6
	tp.set(3, 5)
	fmt.Println("pointer:", *tp, w)
	fmt.Println("pointer named source:", *(*token)(bytesT(w[1:])))

	// Controls: an unnamed target and an alias of one.
	fmt.Println("unnamed:", [4]byte(s), plain(s))

	// Too short and nil slices panic, in both forms.
	_, err := valueOf([]byte{1, 2})
	fmt.Println("value short:", err)
	_, err = valueOf(nil)
	fmt.Println("value nil:", err)
	_, err = pointerOf([]byte{1, 2, 3})
	fmt.Println("pointer short:", err)
	_, err = pointerOf(nil)
	fmt.Println("pointer nil:", err)
}
