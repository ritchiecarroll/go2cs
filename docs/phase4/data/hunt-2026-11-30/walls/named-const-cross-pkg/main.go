package main

import (
	"fmt"

	"go2cs/CrossPkgUntypedStringConst/p"
)

type M string

func (m M) IsX() bool { return m == p.X }

func (m M) IsY() bool { return string(m) == p.Y }

func main() {
	fmt.Println(M("x").IsX(), M("y").IsX(), M("y").IsY())
	var m M = p.X
	fmt.Println(m, m != p.X)
}

const Z = "z"

func (m M) IsZ() bool { return m == Z }
