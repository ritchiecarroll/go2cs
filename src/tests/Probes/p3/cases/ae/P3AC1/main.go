package main

import (
	"fmt"
	"time"
)

const c = 3

type Names []string
type Ints []int
type Bytes []byte
type Ds []time.Duration
type Mons []time.Month
type F32s []float32
type U64s []uint64
type holder struct {
	ns Names
	is Ints
}

func ret(n Names) Names { return append(n, "r", "") }
func take(n Names) int  { return len(n) }

func main() {
	var names Names
	names = append(names, "a")
	names = append(names, "b", "")
	fmt.Println(append(names, "c"), len(append(names, "d"+"e", "")))
	fmt.Println(take(append(names, "x")), ret(names))
	var ints Ints
	ints = append(ints, 1+2)
	ints = append(ints, c, c+1, 'a')
	fmt.Println(len(append(ints, 1+2)), append(ints, 1<<4))
	for i, v := range append(ints, 9, 10) {
		fmt.Print(i, ":", v, " ")
	}
	fmt.Println()
	var bs Bytes
	bs = append(bs, 'a'+1, 1+2, c, 0xff)
	fmt.Println(bs, string(append(bs, 'z')))
	var ds Ds
	ds = append(ds, 5, time.Second, 2*time.Millisecond, c, 1+2)
	fmt.Println(ds)
	var mo Mons
	mo = append(mo, 1, time.March, c+1)
	fmt.Println(mo)
	var fs F32s
	fs = append(fs, 1.5+2, 1, c, 1/2.0)
	fmt.Println(fs)
	var us U64s
	us = append(us, 1+2, 1<<40, c, 1<<3)
	fmt.Println(us)
	h := holder{}
	h.ns = append(h.ns, "h", "")
	h.is = append(h.is, 1+1, c)
	h2 := holder{ns: append(names, "lit"), is: append(ints, 2*3)}
	fmt.Println(h, h2)
	defer fmt.Println(append(names, "deferred", ""))
	fmt.Printf("%T %T %T %T %T\n", names, ints, bs, ds, append(names, ""))
}
