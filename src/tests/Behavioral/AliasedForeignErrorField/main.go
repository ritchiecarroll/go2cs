package main

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
)

// A fork of a standard library package declares the original's error types under its own names, as
// aliases (sigs.k8s.io/json's `type InvalidUnmarshalError = gojson.InvalidUnmarshalError`, k8s.io/utils'
// forked net `type ParseError = stdnet.ParseError`). A pointer to such an alias's composite literal in
// an `error` slot converts through the original type's error adapter, as `&net.ParseError{…}` does, in
// every slot a literal reaches: an element of a slice of anonymous structs written positionally or by
// key, an element through a pointer, a named struct, a map value, a variable and a call argument. A
// value of an alias of a named non-struct type takes the original's value adapter the same way.
type ParseError = net.ParseError

type PathError = fs.PathError

type IP = net.IP

type named struct {
	in  string
	err error
}

func report(err error) string { return err.Error() }

func main() {
	elided := []struct {
		in  string
		err error
	}{
		{"a", &ParseError{Type: "IP address", Text: "a"}},
		{"b", nil},
	}
	keyed := []struct {
		in  string
		err error
	}{
		{in: "c", err: &PathError{Op: "open", Path: "c", Err: fs.ErrNotExist}},
	}
	ptrs := []*struct{ err error }{{&ParseError{Type: "CIDR", Text: "d"}}}
	typed := named{"e", &ParseError{Type: "MAC", Text: "e"}}
	typedKeyed := named{err: &PathError{Op: "stat", Path: "f", Err: fs.ErrExist}}
	m := map[string]error{"g": &ParseError{Type: "host", Text: "g"}}
	var direct error = &ParseError{Type: "port", Text: "h"}
	addrs := []struct {
		host string
		addr fmt.Stringer
	}{{"lo", IP{127, 0, 0, 1}}}

	fmt.Println(elided[0].err, elided[1].err == nil, keyed[0].err, ptrs[0].err)
	fmt.Println(typed.err, typedKeyed.err, m["g"], direct, report(&PathError{Op: "read", Path: "i", Err: fs.ErrClosed}))

	// The value in the slot is the original package's error, so errors.As reaches it by the original name.
	var pe *net.ParseError
	fmt.Println(elided[0].in, typed.in, fmt.Sprintf("%T", typed.err), errors.As(ptrs[0].err, &pe), pe.Text)
	fmt.Println(addrs[0].host, addrs[0].addr, fmt.Sprintf("%T", addrs[0].addr))
}
