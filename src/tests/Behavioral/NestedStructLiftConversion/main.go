// A conversion between two struct types whose fields are unnamed structs, `Other(t)` with `In struct{ X int }` in both. The
// converter records the pair, and a pair for each nested struct where the two sides have a C# type each. It guessed the
// nested names: two such fields side by side, a field name with an underscore, or one C# type shared by both sides gave
// a record of a type that does not exist (CS0246).
package main

import "fmt"

type Two struct {
	In  struct{ X int }
	Out struct{ Y string }
}

type Other struct {
	In  struct{ X int }
	Out struct{ Y string }
}

type Under struct {
	in_side struct{ X struct{ deep_er int } }
}

type Score struct {
	in_side struct{ X struct{ deep_er int } }
}

// Two C# types each: the tags make the nested structs two Go types.
type Tagged struct {
	A struct {
		N int `json:"n"`
	}
	b_c struct {
		M struct {
			K string `json:"k"`
		}
	}
}

type Plain struct {
	A   struct{ N int }
	b_c struct{ M struct{ K string } }
}

type Mixed struct {
	P *struct{ S string }
	L []struct{ S string }
	V struct{ S string }
	W [2]struct{ B int }
}

type Mixed2 struct {
	P *struct{ S string }
	L []struct{ S string }
	V struct{ S string }
	W [2]struct{ B int }
}

func main() {
	t := Two{}
	t.In.X, t.Out.Y = 3, "o"
	o := Other(t)
	o.In.X++
	fmt.Println("side by side:", t, o, Two(o))

	u := Under{}
	u.in_side.X.deep_er = 4
	s := Score(u)
	s.in_side.X.deep_er++
	fmt.Println("underscore:", u, s, Under(s))

	g := Tagged{}
	g.A.N, g.b_c.M.K = 5, "k"
	p := Plain(g)
	p.b_c.M.K += "+"
	fmt.Println("tags:", g, p, Tagged(p))

	w := (struct {
		In  struct{ X int }
		Out struct{ Y string }
	})(t)
	w.Out.Y += "+"
	var x struct {
		In  struct{ X int }
		Out struct{ Y string }
	} = t
	x.In.X = 9
	fmt.Println("unnamed:", t, w, x, Two(w), Other(x))

	m := Mixed{}
	m.V.S = "v"
	m.L = append(m.L, struct{ S string }{"l"})
	n := Mixed2(m)
	n.L[0].S, n.V.S, n.W[1].B = "L", "V", 7
	fmt.Println("mixed:", m, n, Mixed(n).V)

	l := struct{ In struct{ X int } }{}
	l.In.X = 6
	type local struct{ In struct{ X int } }
	c := local(l)
	c.In.X++
	fmt.Println("local:", l, c, struct{ In struct{ X int } }(c))
}
