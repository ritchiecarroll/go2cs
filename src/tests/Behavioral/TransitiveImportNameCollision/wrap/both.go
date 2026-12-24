// Package wrap holds each shape in a file of its own; the methods of a library package are forwarded in package_info.cs.
package wrap

import (
	"fmt"

	"TransitiveImportNameCollision/conn"
)

// wrapped promotes one method of each package called stats, and this file imports neither. Its own Close has a
// pointer receiver, so only *wrapped is a conn.Conn.
type wrapped struct {
	conn.Conn
	n int
}

func (w *wrapped) Close() string { w.n++; return "wrapped" }

// Both reads one promoted method of each package called stats.
func Both() {
	w := &wrapped{conn.New(), 1}
	h, r := w.Handler(), w.Recorder()
	fmt.Println("both:", h.Tag(), r.Count()+w.n)

	var c conn.Conn = w
	fmt.Println("through the interface:", c.Handler().Tag(), c.Recorder().Count(), c.Close(), w.n)
}
