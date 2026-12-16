package main

import (
	"fmt"

	"ForeignGenericClosedAdapterPairs/lib"
)

func main() {
	// Two closed instantiations of one foreign generic, by value, to one non-generic interface.
	var a lib.Aggregation = lib.Hist[int64]{Count: 3}
	var b lib.Aggregation = lib.Hist[float64]{Count: 2.5}
	fmt.Println("aggregation", lib.Kind(a), lib.Kind(b))

	// Two closed instantiations, by pointer, to one generic interface over both arguments.
	si := &lib.Stream[int, string]{}
	sb := &lib.Stream[bool, float64]{}
	var x lib.Bidi[int, string] = si
	var y lib.Bidi[bool, float64] = sb
	x.Send(1)
	x.Send(2)
	y.Send(true)
	fmt.Println("bidi", si.Sent(), sb.Sent(), x.Recv() == "", y.Recv())

	// The same two, to a generic interface over the second argument only.
	var r lib.Receiver[string] = si
	var s lib.Receiver[float64] = sb
	fmt.Println("receiver", r.Recv() == "", s.Recv())
}
