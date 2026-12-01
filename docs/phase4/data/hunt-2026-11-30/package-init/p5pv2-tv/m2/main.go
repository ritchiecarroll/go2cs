package main

import (
	"fmt"

	"go2cs/probe/a"
	"go2cs/probe/b"
	"go2cs/probe/c"
	"go2cs/probe/d"
)

var started = d.Add(len(c.Banner))

func main() {
	fmt.Println(started, a.UserAgent, b.Name, b.Count, c.Banner, c.Len, d.Buf, d.Total)
}
