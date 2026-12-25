package main

import "fmt"

type counter struct{ n int }

func (c *counter) inc() { c.n++ }

type outer struct{ counter }

func run() {
	ps := map[string][]outer{"a)b": {{}, {}}, `c\`: {{}, {}}}
	if len(ps) > 0 {
		// A shadowing local takes a marked name, so the string key follows a name outside ASCII.
		ps := map[string][]outer{"a)b": {{}, {}}, `c\`: {{}, {}}}
		f := ps["a)b"][1].inc
		f()
		f()
		g := ps[`c\`][0].inc
		g()
		defer fmt.Println("deferred", ps["a)b"][0].n)
		defer ps["a)b"][0].inc()
		fmt.Println(ps["a)b"][1].n, ps[`c\`][0].n)
	}
	h := ps["a)b"][1].inc
	h()
	fmt.Println(ps["a)b"][1].n)

	π := map[string][]outer{"a,b": {{}, {}}}
	k := π["a,b"][0].inc
	k()
	k()
	k()
	fmt.Println(π["a,b"][0].n)
}

func main() {
	run()
}
