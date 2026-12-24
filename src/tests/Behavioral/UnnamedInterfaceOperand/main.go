// The unnamed interface in the operand of make, new or append, where no other declaration names it (caddy): a package
// variable that is `make(chan interface{ Close() error })`.
package main

import "fmt"

var (
	a = make(chan interface{ A() int }, 1)
	b = make(map[string]interface{ B() int })
	c = make([]interface{ C() int }, 1)
	d = new(interface{ D() int })
	e = map[string]func(interface{ E() int }) int{"e": func(v interface{ E() int }) int { return v.E() }}
	f = []map[string]interface{ F() int }{{"f": n(6)}}
	g = make(map[interface{ G() int }]bool)
	h = make(chan *interface{ H() int }, 1)
	i = append([]interface{ I() int }(nil), n(9))
	j = make(map[string][]chan interface{ J() int })
	k = [2]interface{ K() int }{n(1)}
)

type n int

func (v n) A() int { return int(v) + 1 }
func (v n) B() int { return int(v) + 2 }
func (v n) C() int { return int(v) + 3 }
func (v n) D() int { return int(v) + 4 }
func (v n) E() int { return int(v) + 5 }
func (v n) F() int { return int(v) + 6 }
func (v n) G() int { return int(v) + 7 }
func (v n) H() int { return int(v) + 8 }
func (v n) I() int { return int(v) + 9 }
func (v n) J() int { return int(v) + 10 }
func (v n) K() int { return int(v) + 11 }
func (v n) L() int { return int(v) + 12 }
func (v n) M() int { return int(v) + 13 }

func local() (int, int) {
	l := make(chan interface{ L() int }, 1)
	l <- n(1)
	m := make(map[int]interface{ M() int })
	m[2] = n(2)
	return (<-l).L(), m[2].M()
}

func main() {
	a <- n(1)
	b["x"] = n(1)
	c[0] = n(1)
	*d = n(1)
	g[n(3)] = true
	var hv interface{ H() int } = n(1)
	h <- &hv
	j["j"] = append(j["j"], make(chan interface{ J() int }, 1))
	j["j"][0] <- n(1)
	fmt.Println((<-a).A(), b["x"].B(), c[0].C(), (*d).D(), e["e"](n(1)), f[0]["f"].F(), g[n(3)], g[n(4)], (*<-h).H(), i[0].I(), (<-j["j"][0]).J(), k[0].K(), k[1] == nil)
	fmt.Println(local())
	fmt.Printf("%T %T\n", a, b)
}
