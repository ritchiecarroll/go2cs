// A pointer converted to an instantiation of another package's interface that constrains its parameter by itself.
package main

import (
	"fmt"

	"ForeignSelfConstraintValue/elem"
	"ForeignSelfConstraintValue/lib"
)

type S struct{ n int }

func (s *S) Double() *S  { return &S{s.n * 2} }
func (s *S) Value() int  { return s.n }
func (s *S) Key() string { return fmt.Sprint("k", s.n) }

func give(n int) lib.Doubler[*S] { return &S{n} }

func keyed() lib.Keyed[*S] { return &S{10} }

func main() {
	var d lib.Doubler[*S] = &S{1}
	fmt.Println(d.Value(), d.Double().Value(), give(3).Double().n)

	var e lib.Doubler[*elem.Node] = &elem.Node{N: 5}
	fmt.Println(e.Double().N)

	var p lib.Keyed[*S] = &S{7}
	var r *S = p.Double()
	fmt.Println(p.Key(), r.Key(), r.n)

	var k lib.Keyed[*elem.Node] = &elem.Node{N: 6}
	var n *elem.Node = k.Double()
	fmt.Println(k.Key(), n.N, keyed().Key())
	keys := map[string]lib.Keyed[*S]{"a": &S{8}}
	fmt.Println(keys["a"].Key())

	var l lib.Loose[*S] = &S{9}
	fmt.Println(l.Double().n)

	fmt.Println(lib.Twice(&S{2}), lib.Twice(&elem.Node{N: 3}))
	var g lib.Getter = lib.Box[*S]{V: &S{4}}
	fmt.Println(g.Get())
	s, ok := d.(*S)
	fmt.Println(s.n, ok)
	list := []lib.Doubler[*S]{&S{1}, d, nil}
	fmt.Println(len(list), list[1] == d, list[2] == nil)
}
