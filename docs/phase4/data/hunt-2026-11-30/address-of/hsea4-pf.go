package main

import "fmt"

type counter struct{ n int }

func (c *counter) inc() { c.n++ }

type pmid struct{ counter }

type pouter struct{ mids [2]pmid }

func run(mss map[string][]pouter, mrs map[rune][]pouter) {
	defer mss[`"q`][1].mids[0].inc()
	defer mss[`a"]"b`][1].mids[0].inc()
	defer mss[""][1].mids[0].inc()
	defer mss["\\"][1].mids[0].inc()
	defer mss["x\"]"][1].mids[0].inc()
	defer mrs['"'][1].mids[0].inc()
	defer mrs['\''][1].mids[0].inc()
	defer mrs[']'][1].mids[0].inc()
	defer mss[fmt.Sprint("a", ")")][1].mids[0].inc()
	func() {}()
}

func main() {
	mss := map[string][]pouter{}
	for _, k := range []string{`"q`, `a"]"b`, "", "\\", "x\"]", "a)"} {
		mss[k] = make([]pouter, 2)
	}
	mrs := map[rune][]pouter{'"': make([]pouter, 2), '\'': make([]pouter, 2), ']': make([]pouter, 2)}
	run(mss, mrs)
	total := 0
	for _, v := range mss {
		total += v[1].mids[0].n
	}
	for _, v := range mrs {
		total += v[1].mids[0].n
	}
	fmt.Println("total", total)
}
