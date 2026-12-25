package main

import "fmt"

const cs = "k"

type Name string

func main() {
	var ss []string
	ss = append(ss, "a"+"b")
	ss = append(ss, "")
	ss = append(ss, ("c"))
	ss = append(ss, "d", "")
	ss = append(ss, "e", "f"+"g", cs, cs+"x")
	fmt.Printf("%q\n", ss)
	var ns []Name
	ns = append(ns, "a")
	ns = append(ns, "")
	ns = append(ns, "b"+"c")
	ns = append(ns, ("d"))
	ns = append(ns, cs)
	ns = append(ns, "e", "")
	ns = append(ns, "f", "g"+"h")
	ns = append(ns, "i", ("j"))
	ns = append(ns, "l", cs, cs+"y")
	ns = append(ns, Name("m"), "n", "")
	fmt.Printf("%q %T %T\n", ns, ns, ns[0])
}
