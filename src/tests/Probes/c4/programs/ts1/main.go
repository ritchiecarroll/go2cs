package main

import "fmt"

type K struct {
	s string
	n int
}

type N string

func one() int        { return 1 }
func bs(s string) []byte { return []byte(s) }
func pair() (int, int) { return 1, 2 }
func sum(a, b int) int { return a + b }

func main() {
	b := []byte("k")
	m := map[string]int{}
	m[string(b)]++
	fmt.Println("inc", m)
	m[string(b)] += 2
	fmt.Println("add", m)
	m[string(b)] += one()
	fmt.Println("call", m)
	m[string(b)] += sum(pair())
	fmt.Println("spread", m)
	m[string(bs("n"))] += 2
	fmt.Println("callkey", m)
	m[string(bs("o"))] += one()
	fmt.Println("callboth", m)
	m[string(bs("p"))]++
	fmt.Println("callinc", m)
	m[string(b)] -= 1
	m[string(b)] |= 64
	m[string(b)] <<= 1
	fmt.Println("ops", m)
	b[0] = 'z'
	fmt.Println("after write", m, m["k"], m["z"])
	sm := map[string]string{}
	sm[string(b)] += "x"
	sm[string(b)] += fmt.Sprint(one())
	fmt.Println(sm)
	km := map[K]int{}
	km[K{string(b), 1}] += one()
	km[K{string(b), 1}]++
	fmt.Println(km)
	am := map[[1]string]int{}
	am[[1]string{string(b)}] += one()
	fmt.Println(am)
	nm := map[N]int{}
	nm[N(b)] += one()
	nm[N(b)]++
	fmt.Println(nm)
	mm := map[string]map[string]int{"z": {}}
	mm[string(b)][string(b)] += one()
	mm[string(b)][string(b)]++
	fmt.Println(mm)
	fm := map[string]float64{}
	fm[string(b)] += 1.5
	fm[string(b)] *= float64(one() + one())
	fmt.Println(fm)
	im := map[any]int{}
	im[string(b)] += one()
	fmt.Println(im)
	sl := map[string][]int{}
	sl[string(b)] = append(sl[string(b)], one())
	fmt.Println(sl)
	b[0] = 'q'
	fmt.Println(m, sm, km, am, nm, mm, fm, im, sl)
}
