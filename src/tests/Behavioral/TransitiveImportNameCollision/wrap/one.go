package wrap

import (
	"fmt"

	"TransitiveImportNameCollision/conn"
)

// counted promotes a method whose result is a type of next/stats, which no file of this package imports, while
// sibling.go imports old/stats: package_info.cs binds the name stats once.
type counted struct {
	conn.Counter
	n int
}

func (c *counted) Close() string { c.n++; return "counted" }

// One reads the promoted method, directly and through the interface.
func One() {
	c := &counted{Counter: conn.NewCounter()}
	var i conn.Counter = c
	fmt.Println("one:", c.Recorder().Count(), i.Recorder().Count(), i.Close(), c.n)
}
