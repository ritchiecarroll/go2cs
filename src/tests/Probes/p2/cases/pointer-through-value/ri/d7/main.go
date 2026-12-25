package main

import (
	"fmt"

	"example.com/probe/lib"
)

type own struct{ error }

func g[X error](x X) string { return x.Error() }

func main() {
	o := &own{fmt.Errorf("e%s", lib.New("a").N)}
	fmt.Println(g(o))
}
