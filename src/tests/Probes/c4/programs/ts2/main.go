package main

import "fmt"

var b = []byte("k")
var m = map[string]int{}

type K struct {
	s string
	n int
}

func pair() (int, int)        { return 1, 2 }
func sum(a, b int) int        { return a + b }
func wr(c byte) int           { b[0] = c; return 8 }
func swap(c string) int       { b = []byte(c); return 8 }
func wp(c byte) (int, int)    { b[0] = c; return 8, 1 }
func reset() int              { m = map[string]int{"new": 1}; return 4 }
func set(k string, n int) int { m[k] = n; return 2 }
func show(s string) {
	fmt.Println(s, m, string(b))
	b = []byte("k")
	m = map[string]int{"k": 100, "z": 200}
}

func main() {
	b := func() []byte { return b }
	_ = b
	show("0")
	run()
	local()
}

func run() {
	m[string(b)] += sum(pair())
	show("1")
	m[string(b)] += wr('z')
	show("2")
	m[string(b)] += sum(wp('z'))
	show("3")
	m[string(b)] /= wr('z')
	show("4")
	m[string(b)] %= sum(wp('z'))
	show("5")
	m[string(b)] -= swap("z")
	show("6")
	m[string(b)] += set("k", 5)
	show("7")
	m[string(b)] += set("k", 5) + sum(pair())
	show("8")
	m[string(b)] += reset()
	show("9")
	m[string(b)] += sum(reset(), set("k", 7))
	show("10")
	m[string(b)] = wr('z')
	show("11")
	m[string(b)] = sum(wp('z'))
	show("12")
	m[string(b)] = m[string(b)] + sum(wp('z'))
	show("13")
	m[string(b[:1])] += sum(wp('z'))
	show("14")
	m[string(b)+"x"] += sum(wp('z'))
	show("15")
	m[(string(b))] *= sum(wp('z'))
	show("16")
	(m[string(b)]) |= sum(wp('z')) + wr('q')
	show("17")
	m[string(b)] <<= sum(pair())
	show("18")
	m[string(b)] &^= sum(wp('z')) & m[string(b)]
	show("19")
}

func local() {
	b := []byte("k")
	km := map[K]int{}
	am := map[[2]string]int{}
	sm := map[string]string{"k": "s"}
	fm := map[string]float64{"k": 1.5}
	gm := map[string][]int{"k": {1, 2}}
	w := func(c byte) (string, string) { b[0] = c; return "p", "q" }
	j := func(a, b string) string { return a + b }
	km[K{string(b), 1}] += sum(pair())
	km[K{n: 2, s: string(b)}] += sum(pair())
	am[[2]string{string(b), "c"}] += sum(pair())
	sm[string(b)] += j(w('z'))
	fmt.Println(sm, string(b))
	b[0] = 'k'
	fm[string(b)] *= float64(sum(pair()))
	gm[string(b)][sum(pair())-2] += sum(pair())
	gm[string(b)] = append(gm[string(b)], sum(pair()))
	fmt.Println(km, am, sm, fm, gm)
}
