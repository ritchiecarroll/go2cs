package user

import (
	"fmt"

	rootkit "P3QBs/kit"
	rootdeep "P3QBs/kit/deep"
	nearkit "P3QBs/in/P3QBs/kit"
	neardeep "P3QBs/in/P3QBs/kit/deep"
)

type Both struct {
	rootkit.Box[rootdeep.Thing]
	Near nearkit.Box[neardeep.Thing]
}

type NearBoth struct {
	nearkit.Box[rootdeep.Thing]
	Root rootkit.Box[neardeep.Thing]
}

type R struct{ rootkit.Item }
type E struct{ nearkit.Item }
type Mixed struct {
	rootkit.Pair[rootkit.Item, neardeep.Thing]
	nearkit.Namer
}

var Table = map[rootkit.Item]neardeep.Thing{rootkit.Default: nearkit.Make("t")}

func Build() Both {
	return Both{Box: rootkit.Wrap(rootkit.Make("b")), Near: nearkit.Wrap(nearkit.Make("n"))}
}

func Run() []string {
	b := Build()
	nb := NearBoth{Box: nearkit.Wrap(rootkit.Make("x")), Root: rootkit.Wrap(nearkit.Make("y"))}
	var ns []rootkit.Namer = []rootkit.Namer{rootkit.Item{}, nearkit.Item{}, R{}, E{}, b.Get(), b.Near.Get(), nb.Get(), nb.Root.Get()}
	out := []string{}
	for _, n := range ns {
		out = append(out, n.Who())
	}
	p := &rootkit.Item{N: 1}
	q := &nearkit.Item{N: 2}
	hp := new(rootdeep.Thing)
	hq := new(neardeep.Thing)
	m := Mixed{Pair: rootkit.Pair[rootkit.Item, neardeep.Thing]{Key: *p, Val: *hq}, Namer: q}
	f := func(i rootkit.Item, j nearkit.Item) string { return i.Who() + "/" + j.Who() }
	var near nearkit.Namer = m
	out = append(out, p.Who(), q.Who(), hp.Who(), hq.Who(), m.Who(), m.Val.Who(), f(*p, *q), near.Who())
	out = append(out, rootkit.Tag, nearkit.Tag, rootdeep.Tag, neardeep.Tag)
	out = append(out, fmt.Sprintf("%T %T %T %T", b.Box, b.Near, nb.Box, nb.Root))
	out = append(out, fmt.Sprint(rootkit.Default.N, nearkit.Default.N, Table[rootkit.Default].Who(), len(Table)))
	switch v := any(b.Near).(type) {
	case rootkit.Box[rootdeep.Thing]:
		out = append(out, "root box "+v.V.S)
	case nearkit.Box[neardeep.Thing]:
		out = append(out, "near box "+v.V.S)
	}
	return out
}
