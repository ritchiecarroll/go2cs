package main

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"
)

type Stats struct {
	N    int
	Sum  float64
	By   map[string]int
	Seen map[string]map[string]bool
	Last [2]int
	List []int
}
type Outer struct {
	In    Stats
	PIn   *Stats
	Arr   [2]Stats
	Sl    []Stats
	Multi map[string][]Stats
	Fn    func(int) int
}
type Matrix [2][2]int
type Env map[string]string
type Registry map[string]Env

func (r Registry) Set(app, k, v string) {
	if r[app] == nil {
		r[app] = Env{}
	}
	r[app][k] = v
}
func (e Env) Append(k, v string) { e[k] += v }
func (m *Matrix) Inc(i, j int)   { m[i][j]++ }
func (s *Stats) Add(k string)    { s.N++; s.By[k]++; s.Last[0], s.Last[1] = s.Last[1], s.N }
func newStats() Stats            { return Stats{By: map[string]int{}, Seen: map[string]map[string]bool{}} }
func idx() int                   { fmt.Print("i"); return 1 }

type Queue[T any] struct {
	items []T
	count map[string]int
}

func (q *Queue[T]) Put(v T) { q.items = append(q.items, v); q.count[fmt.Sprint(v)]++ }

type Matrix2[T int | float64] [][]T

func (m Matrix2[T]) Scale(k T) {
	for i := range m {
		for j := range m[i] {
			m[i][j] *= k
		}
	}
}

func main() {
	o := Outer{In: newStats(), PIn: &Stats{By: map[string]int{}}, Sl: []Stats{newStats()}, Multi: map[string][]Stats{"m": {newStats()}}}
	o.Arr[1].By = map[string]int{}
	o.In.By["a"]++
	o.In.By["a"] += 4
	o.PIn.By["b"]--
	o.Arr[1].By["c"] |= 6
	o.Arr[idx()].N += 2
	o.Arr[idx()].By["d"]++
	o.Sl[0].By["e"] += 3
	o.Sl[0].Last[1]++
	o.Sl[len(o.Sl)-1].List = append(o.Sl[0].List, 1, 2)
	o.Sl[0].List[1] <<= 2
	o.Multi["m"][0].By["f"]++
	o.Multi["m"][0].N++
	o.Multi["m"][0].Sum -= 1.5
	o.Multi["n"] = append(o.Multi["n"], newStats(), Stats{N: 1})
	o.Multi["n"][1].N *= 9
	(&o.In).Add("z")
	o.In.Add("z")
	o.Sl[0].Add("q")
	o.Multi["m"][0].Add("w")
	o.In.Seen["u"] = map[string]bool{}
	o.In.Seen["u"]["v"] = true
	o.In.Seen["u"]["w"] = !o.In.Seen["u"]["v"]
	fmt.Println(o.In, *o.PIn, o.Arr, o.Sl, o.Multi)
	cp := o.In
	cp.N = 100
	cp.By["shared"] = 1
	cp.Last[0] = 77
	fmt.Println(o.In.N, o.In.By, o.In.Last, cp.Last)

	r := Registry{}
	r.Set("app", "HOME", "/x")
	r["app"].Append("HOME", "/y")
	r["app"]["PATH"] += "p"
	r["app"]["PATH"] += ":" + r["app"]["HOME"]
	fmt.Println(r, len(r["app"]), r["none"]["x"] == "")
	delete(r["app"], "PATH")
	if v, ok := r["app"]["PATH"]; !ok {
		fmt.Printf("%q %v\n", v, r)
	}
	var m Matrix
	m.Inc(0, 1)
	m.Inc(0, 1)
	m[1] = m[0]
	m[1][1]--
	pm := &m
	pm[0][0] = 4
	for i, row := range pm {
		row[0] = 9
		pm[i][1] += row[0]
	}
	fmt.Println(m, m == Matrix{{4, 11}, {0, 10}})
	mm := Matrix2[float64]{{1, 2}, {3}}
	mm.Scale(1.5)
	fmt.Println(mm)

	byDay := map[time.Weekday]map[string]time.Duration{}
	for i, d := range []time.Duration{time.Hour, 30 * time.Minute, 45 * time.Second, 15 * time.Minute} {
		day := time.Weekday(i % 2)
		if _, ok := byDay[day]; !ok {
			byDay[day] = make(map[string]time.Duration)
		}
		byDay[day][[]string{"work", "play"}[i/2]] += d
		byDay[day]["total"] += d
	}
	fmt.Println(byDay, byDay[time.Sunday]["total"].Minutes())

	sales := []struct {
		Region, Product string
		Qty             int
		Price           float64
	}{{"N", "a", 2, 1.5}, {"S", "a", 1, 1.5}, {"N", "b", 3, 2}, {"N", "a", 1, 1.25}}
	report := map[string]map[string]float64{}
	qty := map[struct{ R, P string }]int{}
	for _, s := range sales {
		if report[s.Region] == nil {
			report[s.Region] = map[string]float64{}
		}
		report[s.Region][s.Product] += float64(s.Qty) * s.Price
		qty[struct{ R, P string }{s.Region, s.Product}] += s.Qty
	}
	regions := make([]string, 0, len(report))
	for r := range report {
		regions = append(regions, r)
	}
	slices.Sort(regions)
	for _, r := range regions {
		ps := make([]string, 0)
		for p := range report[r] {
			ps = append(ps, p)
		}
		sort.Strings(ps)
		for _, p := range ps {
			fmt.Printf("%-3s%-3s%6.2f\n", r, p, report[r][p])
		}
	}
	fmt.Println(qty, report)

	q := Queue[string]{count: map[string]int{}}
	q.Put("x")
	q.Put("x")
	fmt.Println(q.items, q.count)
	inventory := map[string]*Stats{"w": {N: 1}}
	inventory["w"].N += 5
	inventory["w"].List = append(inventory["w"].List, 3)
	inventory["w"].Last[1]--
	if s := inventory["w"]; s.N > 3 {
		s.Sum = float64(s.N) / 4
	}
	fmt.Printf("%+v\n", *inventory["w"])
	bits := map[string][8]bool{}
	bb := bits["x"]
	bb[3] = true
	bits["x"] = bb
	fmt.Println(bits, bits["none"][7])
	chars := map[rune]int{}
	for _, c := range "hello" {
		chars[c]++
	}
	for _, c := range []rune("hello") {
		if chars[c] == 2 {
			fmt.Printf("%c%d", c, chars[c])
		}
	}
	b := []byte("hello")
	b[0] -= 32
	b[len(b)-1] ^= 1
	s := string(b) + strings.Repeat("!", 2)
	s += fmt.Sprint(len(s))
	fmt.Println(s, s[1:3], s[len(s)-1:])
	grid := [][]rune{[]rune("..."), []rune("...")}
	grid[1][2] = '#'
	grid[0][0]++
	for _, g := range grid {
		fmt.Println(string(g))
	}
	i := 0
	arr := []int{10, 20, 30}
	i, arr[i] = 2, 99
	arr[0], arr[i] = arr[i], arr[0]
	fmt.Println(i, arr)
	fn := map[string]func(...int) int{"sum": func(x ...int) (t int) {
		for _, v := range x {
			t += v
		}
		return
	}}
	fmt.Println(fn["sum"](arr...), fn["none"] == nil)
	var total struct {
		sync map[string]struct{ A, B int }
	}
	total.sync = map[string]struct{ A, B int }{}
	v := total.sync["k"]
	v.A++
	total.sync["k"] = v
	fmt.Printf("%v %+v\n", total, total)
	chs := map[string]chan int{"a": make(chan int, 2)}
	chs["a"] <- 1
	chs["a"] <- len(chs)
	close(chs["a"])
	for v := range chs["a"] {
		fmt.Print(v, " ")
	}
	fmt.Println(<-chs["a"])
}
