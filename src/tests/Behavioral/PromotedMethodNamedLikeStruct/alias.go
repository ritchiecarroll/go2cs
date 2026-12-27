package main

import (
	"bytes"
	"fmt"
	"io"

	"PromotedMethodNamedLikeStruct/noop"
)

// noop.ReadWriter, embedded through an alias of another name, beside an embed that has one of the interface's methods nearer:
// the other method comes from the interface, by a forwarder. C# calls the interface's field ΔReadWriter there, since the struct
// has its name. Where a deeper embed had the interface as ReadWriter, the forwarder took that one, with no error.

type alias = noop.ReadWriter

type writes struct{}

func (writes) Write(p []byte) (int, error) { return 100 + len(p), nil }

type deeper struct{ noop.Other }

func (deeper) Write(p []byte) (int, error) { return 200 + len(p), nil }

type nearOnly struct {
	alias
	writes
}
type nearAndDeep struct {
	alias
	deeper
}
type nearByPointer struct {
	*alias
	deeper
}
type byName struct {
	noop.ReadWriter
	deeper
}
type below struct{ nearAndDeep }

func aliased() {
	near := func() alias { return alias{ReadWriter: bytes.NewBufferString("near near")} }
	deep := func() deeper { return deeper{noop.Other{ReadWriter: bytes.NewBufferString("deep deep")}} }
	n := near()

	for _, v := range []any{nearOnly{alias: near()}, nearAndDeep{near(), deep()}, nearByPointer{&n, deep()}, byName{near(), deep()}, below{nearAndDeep{near(), deep()}}} {
		p := make([]byte, 5)
		_, reads := v.(io.Reader)
		w, writes := v.(io.Writer)
		c, _ := w.Write(p)
		v.(io.Reader).Read(p)
		fmt.Printf("%T %v %v %d %q", v, reads, writes, c, p)

		switch x := v.(type) {
		case nearOnly:
			x.Read(p)
		case nearAndDeep:
			x.Read(p)
		case nearByPointer:
			x.Read(p)
		case byName:
			x.Read(p)
		case below:
			x.Read(p)
		}
		fmt.Printf(" %q\n", p[:4])
	}
}
