// Two unnamed struct types that differ outside can hold equal unnamed structs. The second takes the C# type of the first
// one's inner struct, and the structs inside that one keep their names: the converter wrote Go text for them when an address
// went through the second one.
package main

import "fmt"

type node struct{ ID string }

func (n *node) set(s string)  { n.ID = s }
func (n node) String() string { return "<" + n.ID + ">" }

type setter interface{ set(string) }

func addr() *node {
	var a struct{ Removed struct{ Item struct{ node } } }
	var b struct{ Added struct{ Item struct{ node } } }
	b.Added.Item.ID = "b"
	a.Removed.Item.ID = "a"
	return &b.Added.Item.node
}

// first and second are the two functions of gh's pkg/cmd/discussion/client.
func first() *node {
	var a struct{ Removed struct{ Item struct{ node } } }
	a.Removed.Item.ID = "a"
	var b struct{ Added struct{ Item struct{ node } } }
	b.Added.Item.ID = "first"
	return &b.Added.Item.node
}

func second(k int) *node {
	if k == 0 {
		var a struct {
			Removed struct{ Item struct{ node } } `json:"r"`
		}
		return &a.Removed.Item.node
	}
	var b struct {
		Added struct{ Item struct{ node } } `json:"a"`
	}
	b.Added.Item.ID = "second"
	return &b.Added.Item.node
}

func moreLevels() (*string, *int) {
	var a struct {
		X struct {
			Y struct {
				Z struct {
					S string
					N int
				}
			}
		}
	}
	var b struct {
		W struct {
			Y struct {
				Z struct {
					S string
					N int
				}
			}
		}
	}
	var c struct {
		Q struct {
			Z struct {
				S string
				N int
			}
		}
	}
	c.Q.Z.N = 5
	b.W.Y.Z.S = "deep"
	a.X.Y.Z.S = "no"
	return &b.W.Y.Z.S, &c.Q.Z.N
}

func slices() (*node, *string) {
	var a struct{ L []struct{ In struct{ node } } }
	var b struct{ M []struct{ In struct{ node } } }
	b.M = append(b.M, struct{ In struct{ node } }{struct{ node }{node{"slice"}}})
	var c struct {
		A [2]struct{ In struct{ S string } }
	}
	var d struct {
		B [2]struct{ In struct{ S string } }
	}
	d.B[1].In.S = "array"
	_, _ = a, c
	return &b.M[0].In.node, &d.B[1].In.S
}

func pointers() *node {
	var a struct{ P *struct{ In struct{ node } } }
	var b struct{ Q *struct{ In struct{ node } } }
	b.Q = &struct{ In struct{ node } }{}
	b.Q.In.ID = "pointer"
	_ = a
	return &b.Q.In.node
}

func calls() string {
	var a struct{ One struct{ In struct{ node } } }
	var b struct{ Two struct{ In struct{ node } } }
	b.Two.In.set("called")
	var s setter = &b.Two.In
	f := b.Two.In.set
	f(b.Two.In.ID + " twice")
	s.set(b.Two.In.ID + "!")
	in := b.Two.In
	a.One.In = in
	pin := &b.Two.In
	pin.ID += "?"
	return fmt.Sprint(b.Two.In, a.One.In, in, *pin)
}

func generic[T any](v T) *T {
	var a struct{ One struct{ In struct{ V T } } }
	var b struct{ Two struct{ In struct{ V T } } }
	b.Two.In.V = v
	_ = a
	return &b.Two.In.V
}

func closure() func() *node {
	var a struct{ One struct{ In struct{ node } } }
	return func() *node {
		var b struct{ Two struct{ In struct{ node } } }
		b.Two.In.ID = "closure" + a.One.In.ID
		return &b.Two.In.node
	}
}

func values() {
	var a struct{ One struct{ In struct{ N int } } }
	var b struct{ Two struct{ In struct{ N int } } }
	b.Two.In.N = 7
	a.One = b.Two
	a.One.In = b.Two.In
	x := b.Two.In
	m := map[struct{ N int }]string{{7}: "seven"}
	var v any = b.Two.In
	_, ok := v.(struct{ N int })
	b.Two.In = struct{ N int }{8}
	fmt.Println(a.One == b.Two, x, m[a.One.In], ok, b.Two.In)
	fmt.Printf("%T %T\n", v, b)
	for _, e := range []struct{ In struct{ N int } }{{struct{ N int }{1}}} {
		p := &e.In
		p.N++
		fmt.Println(*p)
	}
}

var pa struct{ Removed struct{ Item struct{ node } } }
var pb struct{ Added struct{ Item struct{ node } } }

func packageVars() *node { return &pb.Added.Item.node }

func other() *node {
	var b struct{ Added struct{ Item struct{ node } } }
	b.Added.Item.ID = "other"
	return &b.Added.Item.node
}

// Un is not visited: it takes the type of pa.Removed, which addr above is waiting for.
type holder struct{ Un struct{ Item struct{ node } } }

func withNamed() *node {
	var h holder
	var b struct{ Added struct{ Item struct{ node } } }
	b.Added.Item.ID = "named"
	h.Un = b.Added
	return &h.Un.Item.node
}

func main() {
	fmt.Println(addr(), first(), second(0), second(1))
	s, n := moreLevels()
	fmt.Println(*s, *n)
	p, q := slices()
	fmt.Println(p, *q, pointers(), calls(), *generic(3), *generic("g"), closure()())
	values()
	pb.Added.Item.ID = "package"
	fmt.Println(packageVars(), other(), withNamed(), pa.Removed.Item)
}
