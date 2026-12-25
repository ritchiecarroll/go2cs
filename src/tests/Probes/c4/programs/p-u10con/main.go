package main

import (
	"fmt"
	"u10con/lib"
)

type pod struct{}

func (*pod) ID() string { return "pod" }

type svc struct{}

func (*svc) ID() string { return "serv" }

func main() {
	var a lib.Agg = lib.Funcs[*pod]{[]*pod{{}}}
	var b lib.Agg = lib.Funcs[*svc]{[]*svc{{}}}
	fmt.Println(a.Count(), b.Count())
}
