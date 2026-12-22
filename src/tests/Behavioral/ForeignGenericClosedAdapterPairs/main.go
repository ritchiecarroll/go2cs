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

	// Two closed instantiations, by pointer, whose interfaces need a method PROMOTED from an embedded interface.
	pi := &lib.Pipe[int, string]{Closer: shut{"pi"}}
	pb := &lib.Pipe[bool, float64]{Closer: shut{"pb"}}
	var u lib.Duplex[int, string] = pi
	var w lib.Duplex[bool, float64] = pb
	var t lib.Tail[string] = pi
	u.Send(7)
	w.Send(false)
	fmt.Println("duplex", u.Close(), w.Close(), t.Close(), pi.Sent(), pb.Sent(), t.Recv() == "")

	// The value twin: two closed instantiations to a non-generic interface whose only method is promoted.
	var n lib.Named = lib.Labeled[int64]{Named: shut{"int64"}, V: 4}
	var m lib.Named = lib.Labeled[float64]{Named: shut{"float64"}, V: 0.5}
	fmt.Println("named", n.Name(), m.Name())
}

type shut struct{ id string }

func (s shut) Close() string { return s.id + " closed" }

func (s shut) Name() string { return s.id }
