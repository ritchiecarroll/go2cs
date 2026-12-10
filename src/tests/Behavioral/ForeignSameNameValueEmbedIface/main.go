package main

import (
	"fmt"
	"io"

	"ForeignSameNameValueEmbedIface/snvlib"
)

// A FOREIGN struct named like the struct it embeds by value (snvlib.Buffer embeds bytes.Buffer), converted to
// interfaces here, in another package: io.Writer and io.Reader are promoted pointer-receiver methods of the embed.
// snvlib.Buf is the non-colliding control.
// Not pinned here: fmt.Stringer, whose String has a BOX receiver on the embed; through a foreign value embed that is
// F1b (GEN-FOREIGN-VALUE-EMBED-BOX-RECEIVER), a separate defect that predates this row.

func emit(w io.Writer, s string) { fmt.Fprintf(w, "<%s>", s) }

func main() {
	b := new(snvlib.Buffer)
	var w io.Writer = b
	emit(w, "one")
	emit(b, "two")
	b.Tmp[0] = 'x'
	fmt.Println(b.String(), b.Len(), string(b.Tmp[:1]))

	var r io.Reader = b
	p := make([]byte, 5)
	n, err := r.Read(p)
	fmt.Println(n, err, string(p[:n]), b.Len())

	c := new(snvlib.Buf)
	emit(c, "control")
	fmt.Println(c.String())
}
