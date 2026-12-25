#!/bin/bash
# usage: PROBE_SRC=<folder> genqb.sh <name>   writes the nearer-namespace program under $PROBE_SRC/<name> with the module called <name>
: "${PROBE_SRC:?set PROBE_SRC to the folder the program is written under}"
N=$1; R=$PROBE_SRC/$N
[ -e $R ] && { echo "exists $N"; exit 1; }
mkdir -p $R/kit/deep $R/in/$N/kit/deep $R/in/$N/user $R/in/$N/only || exit 1
printf 'module %s\n\ngo 1.26\n' $N > $R/go.mod
printf 'kit/deep\nkit\nin/%s/kit/deep\nin/%s/kit\nin/%s/user\nin/%s/only\n.\n' $N $N $N $N > $R/order.txt
for where in root near; do
  if [ $where = root ]; then d=$R/kit; imp=$N/kit/deep; else d=$R/in/$N/kit; imp=$N/in/$N/kit/deep; fi
  cat > $d/deep/deep.go <<EOG
package deep

type Thing struct{ S string }

func (t Thing) Who() string { return "$where deep " + t.S }

const Tag = "$where deep tag"
EOG
  cat > $d/kit.go <<EOG
package kit

import "$imp"

type Item struct{ N int }

func (i Item) Who() string { return "$where kit" }

type Box[T any] struct{ V T }

func (b Box[T]) Get() T { return b.V }

type Namer interface{ Who() string }

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

var Default = Item{N: len("$where")}

const Tag = "$where kit tag"

func Make(s string) deep.Thing { return deep.Thing{S: s} }

func Wrap[T any](v T) Box[T] { return Box[T]{V: v} }
EOG
done
cat > $R/in/$N/user/user.go <<EOG
package user

import (
	"fmt"

	rootkit "$N/kit"
	rootdeep "$N/kit/deep"
	nearkit "$N/in/$N/kit"
	neardeep "$N/in/$N/kit/deep"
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
EOG
cat > $R/in/$N/only/only.go <<EOG
package only

import "$N/in/$N/user"

func Peek(b user.Both, nb user.NearBoth) []string {
	x := b.Near
	y := b.Box
	z := nb.Root
	w := nb.Box
	t := user.Table
	out := []string{x.V.Who(), y.V.Who(), z.Get().Who(), w.Get().Who()}
	for k, v := range t {
		out = append(out, k.Who(), v.Who())
	}
	r := user.R{}
	e := user.E{}
	it, jt := r.Item, e.Item
	return append(out, it.Who(), jt.Who())
}
EOG
cat > $R/main.go <<EOG
package main

import (
	"fmt"

	"$N/in/$N/only"
	"$N/in/$N/user"
	"$N/kit"
)

func main() {
	for i, s := range user.Run() {
		fmt.Println(i, s)
	}
	b := user.Build()
	fmt.Println(only.Peek(b, user.NearBoth{}))
	fmt.Println(kit.Tag, b.Get().Who(), b.Near.V.Who())
}
EOG
