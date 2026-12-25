package main

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"sort"
)

type K struct {
	a int
	b string
}
type KI struct {
	x any
	n int
}
type MyS string
type FK struct{ f float64 }
type MM map[string][]int
type Arr [2]string
type Set[T comparable] map[T]struct{}

func (s Set[T]) Add(v T)           { s[v] = struct{}{} }
func (s Set[T]) Has(v T) bool      { _, ok := s[v]; return ok }
func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v [%T]\n", name, r, r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

func ord(s string, l *[]string) string { *l = append(*l, s); return s }

func main() {
	var nm map[string]int
	try("nil read", func() any { return nm["x"] })
	try("nil write", func() any { nm["x"] = 1; return 0 })
	try("nil delete", func() any { delete(nm, "x"); return len(nm) })
	try("nil range", func() any { n := 0; for range nm { n++ }; return n })
	try("nil incr", func() any { nm["a"]++; return 1 })
	try("nil clear", func() any { clear(nm); return nm == nil })
	try("nil print", func() any { return nm })
	try("nil write any", func() any { var m map[any]int; m[[]int{1}] = 2; return 0 })
	try("nil read unhash", func() any { var m map[any]int; return m[[]int{1}] })
	try("empty read unhash", func() any { m := map[any]int{}; return m[[]int{1}] })
	try("delete unhash", func() any { m := map[any]int{1: 1}; delete(m, any([]int{1})); return 0 })
	try("write unhash", func() any { m := map[any]int{}; m[map[string]int{}] = 1; return 0 })
	try("write unhash fn", func() any { m := map[any]int{}; m[func(int) {}] = 1; return 0 })
	try("write unhash struct", func() any { m := map[any]int{}; m[KI{[]int{1}, 2}] = 1; return 0 })
	try("write unhash KI", func() any { m := map[KI]int{}; m[KI{[]int{1}, 2}] = 1; return 0 })
	try("write unhash arr", func() any { m := map[any]int{}; m[[2]any{1, []string{}}] = 1; return 0 })
	try("commaok unhash", func() any { m := map[any]int{1: 1}; _, ok := m[[]int{}]; return ok })

	nan := math.NaN()
	fm := map[float64]int{}
	fm[nan] = 1
	fm[nan] = 2
	fm[0.0] = 3
	fm[math.Copysign(0, -1)] = 4
	_, ok := fm[nan]
	fmt.Println("nan:", len(fm), ok, fm[0])
	delete(fm, nan)
	s := 0
	for k, v := range fm {
		if k != k {
			s += v
		}
	}
	fmt.Println("nan del:", len(fm), s)
	clear(fm)
	fmt.Println("nan clear:", len(fm))
	for i := range 3 {
		fm[nan] = i
	}
	fmt.Println(fm)
	fk := map[FK]int{{nan}: 1, {0}: 2}
	fk[FK{nan}]++
	fk[FK{math.Copysign(0, -1)}]++
	fmt.Println("fk:", len(fk), fk[FK{0}])
	am := map[any]int{nan: 1, 0.0: 5}
	am[nan] = 2
	am[math.Copysign(0, -1)]++
	fmt.Println("any nan:", len(am), am[0.0], am[0], am[float32(0)])
	cm := map[complex128]int{complex(nan, 0): 1, 0: 2}
	cm[complex(nan, 0)]++
	cm[complex(math.Copysign(0, -1), 0)]++
	fmt.Println("cm:", len(cm), cm[0])
	fa := map[[2]float64]int{{nan, 1}: 1, {0, 0}: 2}
	fa[[2]float64{nan, 1}]++
	fa[[2]float64{math.Copysign(0, -1), 0}]++
	fmt.Println("fa:", len(fa), fa[[2]float64{}])

	im := map[any]string{1: "int", int8(1): "int8", int64(1): "int64", uint(1): "uint", 1.0: "f64", float32(1): "f32", "1": "str", MyS("1"): "mys", true: "bool", K{1, "a"}: "K", [2]int{1, 2}: "arr", 'a': "rune", byte(1): "byte", 1 + 0i: "cplx", struct{}{}: "empty", nil: "nil"}
	fmt.Println("im:", len(im), im[1], im[int8(1)], im[int64(1)], im[uint(1)], im[1.0], im[float32(1)], im["1"], im[MyS("1")], im[true], im[K{1, "a"}], im[[2]int{1, 2}], im['a'], im[int32(97)], im[uint8(1)], im[1+0i], im[struct{}{}], im[nil])
	fmt.Println(im)
	var p1, p2 = new(int), new(int)
	pm := map[*int]int{p1: 1, p2: 2, nil: 3}
	fmt.Println("pm:", len(pm), pm[p1], pm[p2], pm[nil], pm[new(int)])
	c1 := make(chan int)
	chm := map[chan int]int{c1: 1, nil: 2}
	fmt.Println("chm", chm[c1], chm[nil], chm[make(chan int)])

	// range del/ins
	m := map[int]int{}
	for i := range 100 {
		m[i] = i
	}
	n := 0
	for k := range m {
		delete(m, k)
		n++
	}
	fmt.Println("del in range:", n, len(m))
	for i := range 100 {
		m[i] = i
	}
	n = 0
	for k := range m {
		n++
		for j := range 100 {
			if j != k {
				delete(m, j)
			}
		}
	}
	fmt.Println("del others:", n, len(m))
	for k := range m {
		m[k+1000] = 1
		if len(m) > 50 {
			break
		}
	}
	fmt.Println("ins ok", len(m) >= 2)
	clear(m)
	for i := range 10 {
		m[i] = 0
	}
	for k, v := range m {
		m[k] = v + 10
		_ = v
	}
	fmt.Println("upd:", m)
	n = 0
	for range m {
		clear(m)
		n++
	}
	fmt.Println("clear in range:", n, len(m))
	m2 := map[string]int{"a": 1, "b": 2}
	for k, v := range m2 {
		m2["a"] = 100
		m2["b"] = 100
		_, _ = k, v
	}
	fmt.Println(m2)

	km := map[K][]int{{1, "a"}: {1}, {1, "b"}: {2}}
	km[K{1, "a"}] = append(km[K{1, "a"}], 5)
	km[K{9, "z"}] = append(km[K{9, "z"}], 6)
	fmt.Println("km:", km)
	arm := map[Arr]int{{"a", "b"}: 1}
	ak := Arr{"a", "b"}
	arm[ak]++
	ak[1] = "c"
	arm[ak]++
	fmt.Println("arm:", arm, arm[Arr{"a", "b"}])
	arr2 := map[[2][2]int]string{{{1, 2}, {3, 4}}: "x"}
	fmt.Println("arr2:", arr2[[2][2]int{{1, 2}, {3, 4}}], arr2[[2][2]int{}] == "")
	mva := map[string][3]int{"a": {1, 2, 3}}
	t := mva["a"]
	t[0] = 99
	fmt.Println("mva:", mva, mva["zz"], len(mva["zz"]))
	mvs := map[string]K{"a": {1, "x"}}
	u := mvs["a"]
	u.a = 7
	fmt.Println("mvs:", mvs, mvs["zz"])
	mp := map[string]*K{"a": {1, "x"}}
	mp["a"].a = 5
	fmt.Println(mp["a"].a, *mp["a"])
	mm := map[string]map[string]int{}
	try("nested nil write", func() any { mm["a"]["b"] = 1; return 0 })
	fmt.Println("nested read:", mm["a"]["b"], len(mm))
	mo := MM{}
	mo["x"] = append(mo["x"], 1, 2)
	fmt.Printf("%v %+v %#v %T\n", mo, mo, mo, mo)
	fmt.Println("alias:", func() int { q := mo; q["y"] = nil; return len(mo) }())
	// eval order
	var l []string
	xm := map[string]string{ord("k1", &l): ord("v1", &l), ord("k2", &l): ord("v2", &l)}
	xm[ord("k", &l)] = ord("v", &l)
	fmt.Println(l, len(xm))
	// panic in rhs leaves map
	ym := map[string]int{}
	try("rhs panic", func() any { var z int; ym["a"] = 1 / z; return 0 })
	fmt.Println(len(ym))
	ym["a"], ym["b"] = 1, 2
	ym["a"], ym["b"] = ym["b"], ym["a"]
	fmt.Println(ym)
	ym["a"] += 5
	ym["c"] -= 5
	ym["d"] |= 3
	fmt.Println(ym)
	st := Set[string]{}
	st.Add("q")
	fmt.Println(st.Has("q"), st.Has("r"), len(st), st)
	fmt.Println(maps.Equal(ym, maps.Clone(ym)), slices.Sorted(maps.Keys(ym)), slices.Collect(maps.Values(map[int]int{1: 2})))
	maps.DeleteFunc(ym, func(k string, v int) bool { return v < 0 })
	fmt.Println(ym, maps.Clone(nm) == nil)
	pr := map[any]int{"b": 1, "a": 2, 3: 3, 1: 4, 2.5: 5, true: 6, false: 7, int8(4): 8, nil: 9, K{2, "b"}: 1, K{1, "z"}: 3, [2]int{2, 1}: 1, [2]int{1, 9}: 1}
	fmt.Println(pr)
	fmt.Println(map[bool]int{true: 1, false: 0}, map[[2]int]bool{{2, 1}: true, {1, 5}: false}, map[K]int{{2, "a"}: 1, {1, "z"}: 2, {1, "b"}: 3})
	fmt.Println(map[float64]string{nan: "n", 1: "1", -1: "-1", math.Inf(1): "i", math.Inf(-1): "-i"})
	fmt.Printf("%#v %#v\n", map[string]any{"b": nil, "a": 1.0}, map[K]bool{{1, "a"}: true})
	keys := make([]int, 0)
	for k := range map[int]bool{3: true, 1: true, 2: true} {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	fmt.Println(keys)
	type big struct {
		a, b, c, d int64
		s          string
		i          any
	}
	bm := map[big]int{{a: 1, s: "x", i: 5}: 1}
	bm[big{a: 1, s: "x", i: 5}]++
	bm[big{a: 1, s: "x", i: int8(5)}]++
	fmt.Println(len(bm), bm[big{a: 1, s: "x", i: 5}])
	ifm := map[fmt.Stringer]int{nil: 1}
	ifm[nil]++
	fmt.Println(ifm, len(ifm))
	mf := map[string]func(int) int{"d": func(i int) int { return i * 2 }}
	fmt.Println(mf["d"](4), mf["e"] == nil)
	try("nil func in map", func() any { return mf["e"](1) })
	inv := map[string]int{"a\xff": 1, "a\xfe": 2, "a\ufffd": 3}
	fmt.Println(len(inv), inv["a\xff"], inv["a\xfe"], inv["a\ufffd"])
	bs := []byte("key")
	sm := map[string]int{string(bs): 1}
	bs[0] = 'X'
	fmt.Println(sm["key"], sm[string(bs)])
}
