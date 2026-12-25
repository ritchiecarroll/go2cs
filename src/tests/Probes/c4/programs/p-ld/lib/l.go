package lib

type A interface{ Dec() string }
type V string

func (v V) Dec() string { return string(v) }

type P struct{ S string }

func (p *P) Dec() string { return p.S }

type M struct{ A }
type MM struct{ M }
type PM struct{ *M }
type N struct{ V }
type Q struct{ P }
type hid struct{ A }
type H struct{ hid }

func MakeH(s string) H { return H{hid{V(s)}} }

type hiddenIface interface{ Dec() string }
type HI struct{ hiddenIface }

func MakeHI(s string) HI { return HI{V(s)} }

type Two struct {
	M
	N2
}
type N2 struct{ X int }

func Call(a A) string { return a.Dec() }
