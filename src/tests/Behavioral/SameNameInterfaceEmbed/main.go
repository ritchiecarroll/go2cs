// Guards a struct that embeds an INTERFACE of its own simple name from another package: the everyday
// wrapper idiom `type Conn struct { net.Conn }`, and golang.org/x/text's `type Encoding struct
// { encoding.Encoding }`.
//
// A C# member cannot share its enclosing type's name (CS0542), so the converter declares the embed field
// as `ΔConn`. Two readers spelled it `Conn` instead. The implement generator derived the forwarding
// field from the INTERFACE's simple name, so every promoted member of an adapter forwarded through
// `Conn`: inside `struct Conn` that binds the TYPE (CS0120, the value adapter) and is no member of it
// (CS1061, the method-set entries and the pointer adapter). And the converter's promoted-call hop
// through an interface embed (`pc.LocalAddr()` emitted `(~pc).Conn.LocalAddr()`) skipped the rename
// the explicit selector `pc.Conn` already took (CS1061). Each wrapper below is cast to its interface by
// VALUE and by POINTER and calls a promoted member directly, and the net.Conn-shaped one overrides a
// member so promotion and override are both exercised. The same-name STRUCT embeds at the end
// (`Builder`, `Reader`) are the controls: a struct embed's field was already right.
package main

import (
	"context"
	"fmt"
	"io"
	"strings"

	"SameNameInterfaceEmbed/shapes"
	"SameNameInterfaceEmbed/wire"
)

// Conn wraps a net.Conn-shaped interface and overrides RemoteAddr; the other members promote.
type Conn struct {
	shapes.Conn
	label string
}

func (c Conn) RemoteAddr() string { return c.label + "@" + c.Conn.RemoteAddr() }

// Writer wraps io.Writer and adds nothing.
type Writer struct {
	io.Writer
}

type ctxKey string

const tagKey ctxKey = "tag"

// Context wraps context.Context and overrides Value.
type Context struct {
	context.Context
	tag string
}

func (c Context) Value(key any) any {
	if key == tagKey {
		return c.tag
	}

	return c.Context.Value(key)
}

// Builder and Reader are the same-name STRUCT embeds.
type Builder struct {
	strings.Builder
}

type Reader struct {
	*strings.Reader
}

// wireConn is an alias, because the embed's field name `Conn` is taken: grpc's syscallConn embeds net.Conn and
// syscall.Conn this way. The generator names the class of each embed's promoted methods from the interface's simple
// name, so the two were one class twice (CS0101).
type wireConn = wire.Conn

type bothConn struct {
	shapes.Conn
	wireConn
}

func wrapBoth(raw wire.Conn, c shapes.Conn) shapes.Conn {
	return &bothConn{Conn: c, wireConn: raw}
}

func useConn(name string, c shapes.Conn) {
	n, err := c.Write([]byte("ping"))
	fmt.Println(name, "write", n, err)

	buf := make([]byte, 8)
	n, err = c.Read(buf)
	fmt.Println(name, "read", string(buf[:n]), err)

	fmt.Println(name, c.LocalAddr(), c.RemoteAddr())

	first := c.Close()
	fmt.Println(name, "close", first, c.Close())
}

func main() {
	// net.Conn shape: the value adapter, then the pointer adapter, then the embed read directly.
	useConn("value", Conn{Conn: shapes.NewPipe("v"), label: "val"})

	pc := &Conn{Conn: shapes.NewPipe("p"), label: "ptr"}
	useConn("pointer", pc)
	fmt.Println(pc.Conn.RemoteAddr(), pc.LocalAddr(), pc.RemoteAddr())

	// io.Writer shape: the value adapter through fmt.Fprintf, the pointer adapter through io.WriteString.
	var sb strings.Builder
	w := Writer{Writer: &sb}
	fmt.Fprintf(w, "value %d;", 1)
	io.WriteString(&w, "pointer;")
	n, err := w.Write([]byte("direct"))
	fmt.Println(sb.String(), n, err)

	// context.Context shape: the value adapter as a parent of WithValue, the pointer adapter as a parent of
	// WithCancel.
	base := Context{Context: context.Background(), tag: "t1"}
	derived := context.WithValue(base, ctxKey("k"), "v")
	fmt.Println(derived.Value(tagKey), derived.Value(ctxKey("k")), derived.Value(ctxKey("missing")))

	_, has := base.Deadline()
	fmt.Println("deadline", has, base.Done() == nil, base.Err())

	var pctx context.Context = &Context{Context: context.Background(), tag: "t2"}
	cctx, cancel := context.WithCancel(pctx)
	fmt.Println(cctx.Value(tagKey), cctx.Err())
	cancel()
	<-cctx.Done()
	fmt.Println(cctx.Err(), pctx.Err())

	// Two interfaces of one simple name in one struct, each promoting its own methods.
	both := wrapBoth(wire.Fixed(7), shapes.NewPipe("both"))
	useConn("both", both)
	raw, isWire := both.(wire.Conn)
	fmt.Println("wire", isWire, raw.Handle())

	// Controls: same-name STRUCT embeds, by pointer (Builder) and by value over a pointer embed (Reader).
	var b Builder
	b.WriteString("built")
	fmt.Fprintf(&b, "+%d", 2)
	fmt.Println(b.String(), b.Len())

	r := Reader{strings.NewReader("read-all")}
	all, err := io.ReadAll(r)
	fmt.Println(string(all), err, r.Len())
}
