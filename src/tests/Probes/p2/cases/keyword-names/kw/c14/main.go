// DefinedInterfaceOverNamed guards conversions between a DEFINED type over a named interface and that interface
// (moby/go-archive's `type breakoutError error`). The defined type is emitted as a C# alias of the interface, so
// the two are one C# type and a conversion between them is the identity; it was wrapped in a value adapter
// `breakoutErrorᴠerror` that nothing generates (CS0246). A chain of two such types (`type escapeError breakoutError`, once aliased
// to a nested `main_package.breakoutError` that does not exist, CS0426), an alias of one, and a defined type over
// io.Reader take the same identity. The near miss is a real interface that EMBEDS error and adds a method, which
// still converts through the C# inheritance its declaration carries.
package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

type breakoutError error

// A defined type over a defined type over error.
type escapeError breakoutError

// An alias of a defined type over error.
type aliasError = breakoutError

type source io.Reader

// A chain of three over a local interface, met through a pointer; and a chain that ends in a Go alias.
type Shape interface{ lock() int }

type Solid Shape
type Brick Solid
type Block Brick

type ShapeAlias = Shape
type OverAlias ShapeAlias

type Sq struct{ side int }

func (s *Sq) lock() int { return s.side * s.side }

func kind(v any) string {
	switch v.(type) {
	case Block:
		return "block"
	default:
		return "other"
	}
}

// Near miss: a real interface over error.
type codedError interface {
	error
	event() int
}

type codeErr struct{ code int }

func (e codeErr) Error() string { return fmt.Sprint("code ", e.code) }
func (e codeErr) event() int    { return e.code }

func check(bad bool) error {
	if bad {
		return breakoutError(fmt.Errorf("invalid link %q", "x"))
	}

	return nil
}

func escape() error {
	var e escapeError = escapeError(errors.New("escaped"))
	return e
}

func main() {
	err := check(true)
	var be breakoutError
	fmt.Println(err, errors.As(err, &be), be != nil, check(false) == nil)

	be = err
	var back error = be
	fmt.Println(back == err, be.Error())

	fmt.Println(escape())

	var ae aliasError = be
	fmt.Println(ae.Error())

	var r source = strings.NewReader("read me")
	data, _ := io.ReadAll(r)
	fmt.Println(string(data))

	var plain io.Reader = r
	fmt.Println(plain != nil)

	var bl Block = &Sq{3}
	var sh Shape = bl
	var so Solid = &Sq{2}
	var oa OverAlias = &Sq{4}
	fmt.Println(bl.lock(), sh.lock(), so.lock(), oa.lock(), kind(bl), kind(3))

	var ce codedError = codeErr{7}
	var asErr error = ce
	fmt.Println(asErr, ce.event())
}
