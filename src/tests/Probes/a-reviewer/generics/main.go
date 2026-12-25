// gen12 writes a Go program about generics: a fixed library of generic functions and types (lib.go.txt), crossed with
// type arguments. Each unit is one function u00001() string; main prints "id label | result", one line a unit, and a
// unit that panics prints PANIC on its own line.
// usage: gen12 [skipfile] > main.go ; skipfile holds one unit id per line to leave out.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// flags: C comparable, O ordered, N number, S has String(), I ~int|~string, J ~int with String()
type targ struct{ name, typ, a, b, c, flags string }

var targs = []targ{
	{"int", "int", "3", "1", "2", "CONI"},
	{"string", "string", `"b"`, `"a"`, `"c"`, "COI"},
	{"float64", "float64", "2.5", "1.5", "3.5", "CON"},
	{"uint8", "uint8", "3", "1", "250", "CON"},
	{"MyInt", "MyInt", "MyInt(3)", "MyInt(1)", "MyInt(2)", "CONISJ"},
	{"Str", "Str", `Str("y")`, `Str("x")`, `Str("z")`, "COI"},
	{"Pt", "Pt", "Pt{3, 4}", "Pt{1, 2}", "Pt{5, 6}", "CS"},
	{"Arr", "Arr", "Arr{[2]int{3, 4}, 1}", "Arr{[2]int{1, 2}, 2}", "Arr{n: 3}", "C"},
	{"*Pt", "*Pt", "pa", "pb", "pc", "CS"},
	{"Op", "Op", "opA", "opB", "opC", "S"},
	{"Duration", "time.Duration", "3 * time.Second", "time.Millisecond", "2 * time.Minute", "CONS"},
	{"[]int", "[]int", "[]int{3}", "[]int{1, 2}", "nil", ""},
	{"map", "map[string]int", `map[string]int{"k": 3}`, `map[string]int{"a": 1, "b": 2}`, "nil", ""},
	{"any", "any", "any(3)", `any("s")`, "any(Pt{1, 2})", "C"},
	{"error", "error", "errA", "errB", "error(nil)", "C"},
	{"bool", "bool", "true", "false", "true", "C"},
	{"Pair", "Pair[int, string]", `Pair[int, string]{3, "x"}`, `Pair[int, string]{1, "y"}`, `Pair[int, string]{}`, "C"},
	{"Opt", "Opt[Pt]", "Some(Pt{3, 4})", "None[Pt]()", "Some(Pt{})", "C"},
}

// need: flags T must have. two: also crossed with a second type argument U. $T $a $b $c, $U $ua $ub.
type tmpl struct{ name, need string; two bool; body string }

var tmpls = []tmpl{
	{"zero", "", false, `z := Zero[$T]()
	var y $T = ZeroNamed[$T]()
	return fmt.Sprintf("%v %+v %v", z, []$T{y, $a}, [2]$T{})`},
	{"ptr swap", "", false, `p, q := Ptr[$T]($a), Ptr[$T]($b)
	Swap(p, q)
	x, y := $T($c), $T($a)
	Swap(&x, &y)
	return fmt.Sprint(*p, *q, Deref(p), x, y)`},
	{"map filter reduce", "", false, `xs := []$T{$a, $b, $c}
	ss := Map(xs, func(v $T) string { return fmt.Sprint(v) })
	id := Map(xs, Ident[$T])
	n := Reduce(xs, 0, func(n int, v $T) int { return n + len(fmt.Sprint(v)) })
	keep := Filter(xs, func(v $T) bool { return len(fmt.Sprint(v)) > 1 })
	return fmt.Sprint(ss, id, n, len(keep), keep)`},
	{"describe", "", false, `return Describe[$T]($a) + "; " + Describe($T($b)) + "; " + Describe[$T]($c) + "; " + Describe(Zero[$T]())`},
	{"apply compose", "", false, `first := func(v $T) $T { return v }
	other := $T($b)
	swap := func($T) $T { return other }
	f := Compose(swap, func(v $T) string { return fmt.Sprint("<", v, ">") })
	g := Compose(f, func(s string) int { return len(s) })
	return fmt.Sprint(Apply[$T]($a), Apply($T($a), first, swap), Apply($T($c), swap, first), f($a), g($c))`},
	{"safe must finally", "", false, `v, err := Safe(func() $T { return $a })
	w, err2 := Safe(func() $T { panic("boom") })
	m := Must[$T]($b, nil)
	_, err3 := Safe(func() $T { return Must[$T]($c, errors.New("bad")) })
	return fmt.Sprint(v, err, w, err2, m, err3, Finally([]$T{$a, $b, $c}))`},
	{"stack", "", false, `var s Stack[$T]
	_, ok0 := s.Pop()
	s.Push($a)
	push := s.Push
	push($b)
	(*Stack[$T]).Push(&s, $c)
	n := Stack[$T].Len(s)
	top := s.Peek()
	v1, ok1 := s.Pop()
	v2, _ := s.Pop()
	return fmt.Sprintf("%v %v %v %v %v %v %v %+v", ok0, n, top, v1, ok1, v2, s.Len(), s)`},
	{"list iter", "", false, `l := &List[$T]{}
	l.Push($a)
	l.Push($b)
	l.Push($c)
	r := l.Reverse()
	var idx []int
	for i, v := range l.Indexed() {
		if i == 2 {
			break
		}
		_ = v
		idx = append(idx, i)
	}
	return fmt.Sprint(l.All(), r.All(), l.Len(), Collect(r.Iter()), slices.Collect(l.Iter()), idx)`},
	{"box", "", false, `b := NewBox[$T]($a)
	get := b.Get
	b.Set($b)
	set := b.Set
	set($c)
	b.Put("k", $a).Put("j", $b)
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.f = func(v $T) $T { return v }
	tail := b.Chain($b).Chain($c)
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), b.Depth(), tail.Depth(), tail.Get(), len(b.m))`},
	{"wrapper", "", false, `w := Wrapper[$T]{Box: Box[$T]{v: $a}, tag: "w"}
	w.Set($b)
	pw := &w
	pw.Set($c)
	c := w
	c.Set($a)
	return fmt.Sprint(w.Tagged(), w.Get(), w.History(), c.Get(), pw.Box.Get(), len(c.History()))`},
	{"pair", "", false, `p := PairOf[$T, int]($a, 7)
	q := p.Swap()
	p.SetFirst($b)
	pp := &p
	pp.SetFirst($c)
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	return fmt.Sprintf("%v %+v %v %v %v %v %v", p, q, a, n, n2, a2, First(q))`},
	{"opt", "", false, `s, n := Some[$T]($a), None[$T]()
	other := $T($c)
	f := func($T) $T { return other }
	return fmt.Sprintf("%v %v %v %v %+v", s.OrElse($b), n.OrElse($b), s.Then(f).OrElse($b), n.Then(f).OrElse($b), []Opt[$T]{s, n})`},
	{"zip flatten repeat", "", false, `xs := []$T{$a, $b, $c}
	ps := Zip(xs, []string{"p", "q"})
	as, bs := Unzip(ps)
	return fmt.Sprintf("%v %+v %v %v %v %v", ps, ps[:1], as, bs, Flatten([][]$T{{$a}, nil, {$b, $c}}), Repeat[$T]($c, 2))`},
	{"chan", "", false, `ch := make(chan $T, 3)
	ch <- $a
	ch <- $b
	first := <-ch
	ch <- $c
	return fmt.Sprint(first, Drain(ch), len(Drain(make(chan $T))))`},
	{"fn type", "", false, `other := $T($b)
	var f Fn[$T] = func(v $T) $T { return v }
	g := Fn[$T](func($T) $T { return other })
	t := f.Twice()
	return fmt.Sprint(t($a), g.Twice()($c), Apply($T($a), f, g, t))`},
	{"table memo", "", false, `t := NewTable[string, $T]()
	t.Put("x", $a)
	t.Put("y", $b)
	t.Put("x", $c)
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, count := Memo(func(k string) $T { calls++; return t.Or(k, $b) })
	m("x")
	m("x")
	m("q")
	return fmt.Sprintf("%v %v %v %v %v %v %+v %v %v", v, ok, z, ok2, t.Or("none", $a), t.keys, t.Pairs(), calls, count())`},
	{"container interface", "", false, `var c Container[$T] = &Stack[$T]{}
	c.Push($a)
	var d Container[$T] = &List[$T]{}
	d.Push($b)
	d.Push($c)
	out := ""
	for _, x := range []any{c, d, Stack[$T]{}, Opt[$T]{}, PairOf[$T, int]($a, 1), 5} {
		switch v := x.(type) {
		case *Stack[$T]:
			out += fmt.Sprint("stack", v.Len(), " ")
		case *List[$T]:
			out += fmt.Sprint("list", v.All(), " ")
		case Container[$T]:
			out += "container "
		case Pair[$T, int]:
			out += fmt.Sprint("pair", v.First, " ")
		case Opt[$T]:
			out += fmt.Sprint("opt", v.ok, " ")
		default:
			out += "other "
		}
	}
	s, isStack := c.(*Stack[$T])
	_, isList := c.(*List[$T])
	return fmt.Sprint(out, c.Len(), d.Len(), isStack, isList, s.Peek())`},
	{"local slice and map types", "", false, `type L []$T
	type M map[string]$T
	s := L{$a, $b}
	c := Clone(s)
	c[0] = $c
	last, ok := Last(c)
	_, none := Last(L(nil))
	m := M{"k": $a, "j": $b}
	return fmt.Sprint(s, c, last, ok, none, MapLen(m), SortedKeys(m))`},
	{"slices pkg", "", false, `xs := []$T{$a, $b, $c}
	ys := slices.Clone(xs)
	slices.Reverse(ys)
	i := slices.IndexFunc(xs, func(v $T) bool { return fmt.Sprint(v) == fmt.Sprint($T($c)) })
	zs := slices.Insert(slices.Delete(slices.Clone(xs), 0, 1), 1, $a)
	return fmt.Sprint(ys, i, zs, len(slices.Grow(xs, 4)), slices.Repeat(xs[:1], 2), slices.Concat(xs[:1], ys[:1]))`},
	{"types", "", false, `return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T", Pair[$T, int]{}, &Stack[$T]{}, Opt[$T]{}, Fn[$T](nil), &List[$T]{}, NewBox[$T]($a), NewTable[string, $T](), Wrapper[$T]{})`},
	{"types nested", "", false, `return fmt.Sprintf("%T|%T|%T|%T|%T|%T", []Pair[$T, string]{}, map[string]Opt[$T]{}, func($T) Pair[$T, $T] { return Pair[$T, $T]{} }, Zero[$T](), []$T{}, &Node[$T]{})`},
	{"plus v", "", false, `b := Box[$T]{v: $a, xs: []$T{$b}}
	return fmt.Sprintf("%+v|%+v|%+v|%v", PairOf[$T, $T]($a, $b), Some[$T]($c), Stack[$T]{xs: []$T{$a}}, b.xs)`},
	// comparable
	{"equal contains uniq", "C", false, `xs := []$T{$a, $b, $c, $a}
	return fmt.Sprint(Equal[$T]($a, $a), Equal[$T]($a, $b), Contains(xs, $T($c)), Index(xs, $T($b)), Index(xs[:1], $T($b)), Uniq(xs), IsZero[$T]($a), IsZero(Zero[$T]()), slices.Contains(xs, $T($a)), slices.Index(xs, $T($c)))`},
	{"set dict group", "C", false, `s := Set[$T]{}
	a1, a2 := s.Add($a), s.Add($a)
	s.Add($b)
	d := Dict[$T, int]{$a: 1}
	d[$b]++
	d[$a] += 10
	g := Group([]$T{$a, $b, $a}, func(v $T) bool { return v == $T($a) })
	return fmt.Sprint(a1, a2, len(s), s.Has($b), s.Has($c), d.Has($a), d.Has($c), d.Size(), d[$a], len(g[true]), len(g[false]))`},
	{"struct equality", "C", false, `p, q := PairOf[$T, int]($a, 1), PairOf[$T, int]($a, 1)
	r := PairOf[$T, int]($b, 1)
	o1, o2 := Some[$T]($a), Some[$T]($a)
	m := map[Pair[$T, int]]string{p: "p"}
	m[q] += "q"
	m[r] += "r"
	return fmt.Sprint(p == q, p == r, o1 == o2, o1 == None[$T](), len(m), m[p], any(p) == any(q), Equal(p, q), Equal(o1, Some[$T]($b)))`},
	{"table keyed", "C", false, `t := NewTable[$T, string]()
	t.Put($a, "a")
	t.Put($b, "b")
	t.Put($a, "again")
	v, ok := t.Get($a)
	_, ok2 := t.Get($c)
	n := 0
	t.Each(func(k $T, s string) { n += len(s) })
	return fmt.Sprint(v, ok, ok2, len(t.keys), n, t.Or($c, "def"))`},
	// ordered
	{"max min sort", "O", false, `xs := []$T{$a, $b, $c}
	ys := slices.Clone(xs)
	slices.Sort(ys)
	i, found := slices.BinarySearch(ys, $T($c))
	return fmt.Sprint(Max[$T]($a, $b, $c), Max($T($b)), Min[$T]($a, $b), Clamp[$T]($c, $b, $a), Sorted(xs), xs, ys, slices.Max(xs), slices.Min(xs), i, found, cmp.Compare[$T]($a, $b), min($T($a), $T($b)), max($T($a), $T($c)))`},
	{"tree", "O", false, `var t *Tree[$T]
	for _, v := range []$T{$a, $b, $c, $b} {
		t = t.Insert(v)
	}
	var out []$T
	t.Walk(func(v $T) { out = append(out, v) })
	return fmt.Sprint(out, t.v, t.left != nil, t.right != nil)`},
	{"sort by", "O", false, `ps := []Pair[$T, string]{{$a, "a"}, {$b, "b"}, {$c, "c"}, {$b, "b2"}}
	byKey := SortBy(ps, func(p Pair[$T, string]) $T { return p.First })
	byLen := SortBy(ps, func(p Pair[$T, string]) int { return -len(p.Second) })
	return fmt.Sprint(byKey, byLen, SortedKeys(map[$T]int{$a: 1, $b: 2, $c: 3}))`},
	// numbers
	{"arithmetic", "N", false, `c := Counter[$T]($b)
	c()
	n := Num[$T]{$a}
	n.Inc()
	pn := &n
	pn.Inc()
	v := Vec[$T]{$a, $b, $b}
	return fmt.Sprint(Sum[$T]($a, $b, $b), Sum[$T](), Add[$T]($a, $b), Mul[$T]($a, $a), Half[$T]($a), Less[$T]($b, $a), c(), c(), n.Plus(Num[$T]{$b}), n.As(), v.Sum(), v.Map(func(x $T) $T { return x + x }), Scale[$T]($a, 2.5))`},
	{"convert", "N", true, `x, y := $T($a), $T($b)
	u := Convert[$T, $U](x)
	back := Convert[$U, $T](u)
	return fmt.Sprintf("%v %v %v %v %T %T", u, back, ConvertTo[$U](y), ConvertTo[$T]($U($ua)), u, Add(u, ConvertTo[$U](y)))`},
	// methods through constraints
	{"stringer", "S", false, `n := Named[$T]{$a}
	label := n.Label
	return fmt.Sprint(Join[$T]($a, $b, $c), Join[$T](), n.Label(), label(), Map([]$T{$a, $b}, $T.String), Join(Map([]$T{$c}, Ident[$T])...))`},
	{"int or string", "I", false, `return fmt.Sprint(Concat[$T]($a, $b), Concat(Concat($T($a), $T($b)), $T($c)), Concat[$T]($c, $c) == $T($c))`},
	{"stringer int", "J", false, `return fmt.Sprint(Tag[$T]($a), Tag($T($b)), Map([]$T{$a, $c}, Tag[$T]))`},
	// two type parameters
	{"map to U", "", true, `xs := []$T{$a, $b, $c}
	us := Map(xs, func($T) $U { return $ua })
	ps := Map(xs, func(v $T) Pair[$T, $U] { return PairOf(v, $U($ub)) })
	n := Reduce(ps, []$U(nil), func(acc []$U, p Pair[$T, $U]) []$U { return append(acc, p.Second) })
	f := Compose(func(v $T) $U { return $ub }, func(u $U) Pair[$U, $T] { return PairOf(u, $T($a)) })
	return fmt.Sprintf("%v %v %v %+v %T", us, ps, n, f($c), ps)`},
	{"pair of two", "", true, `p := PairOf[$T, $U]($a, $ua)
	q := p.Swap()
	q.SetFirst($ub)
	t := NewTable[string, Pair[$T, $U]]()
	t.Put("p", p)
	got, ok := t.Get("p")
	_, miss := t.Get("q")
	var x any = p
	_, isP := x.(Pair[$T, $U])
	return fmt.Sprintf("%v %+v %v %v %v %v %v %T %T", p, q, First(q), got, ok, miss, isP, q, Zip([]$T{$b}, []$U{$ua}))`},
	// ---- second batch ----
	{"nested generics", "", false, `t := NewTable[string, Opt[$T]]()
	t.Put("s", Some[$T]($a))
	t.Put("n", None[$T]())
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st Stack[Pair[$T, int]]
	st.Push(PairOf[$T, int]($b, 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	bb := NewBox(NewBox[$T]($c))
	oo := Some(Some[$T]($a))
	l := &List[*Box[$T]]{}
	l.Push(NewBox[$T]($b))
	return fmt.Sprintf("%v %v %v %v %v %v %v %v %v %+v", got.OrElse($b), miss.OrElse($c), ok, top, empty.Second, ok2, bb.Get().Get(), oo.OrElse(None[$T]()).OrElse($b), l.All()[0].Get(), Pair[Opt[$T], []$T]{Some[$T]($a), nil})`},
	{"value copies", "", false, `b := *NewBox[$T]($a)
	c := b
	c.Set($b)
	p := PairOf[$T, $T]($a, $b)
	q := p
	q.First = $c
	arr := [2]$T{$a, $b}
	brr := arr
	brr[0] = $c
	x := $T($a)
	old := Mutate(&x, $b)
	cp, cptr := CopyOf(x)
	Mutate(cptr, $c)
	tw := MakeTwin[$T]($a)
	tw2 := tw
	tw2.Second = $b
	xs := []$T{$a, $b}
	ys := xs
	ys[0] = $c
	return fmt.Sprint(b.Get(), c.Get(), len(b.xs), len(c.xs), p, q, arr, brr, x, old, cp, *cptr, tw, tw2, xs)`},
	{"embedded pointer box", "", false, `w := PW[$T]{Box: NewBox[$T]($a), n: 1}
	w.Set($b)
	v := w
	v.Set($c)
	get := w.Get
	w.Box = NewBox[$T]($a)
	return fmt.Sprint(w.Get(), v.Get(), get(), v.History(), w.History(), v.Box != w.Box)`},
	{"gen curry either", "", false, `next := Gen[$T]($a, $b)
	v1, ok1 := next()
	v2, _ := next()
	v3, ok3 := next()
	add := Curry(func(a $T, n int) []$T { return Repeat(a, n) })
	return fmt.Sprint(v1, ok1, v2, v3, ok3, add($c)(2), Either[$T](true, $a, $b), Either(false, $T($a), $T($b)), Count(slices.Values([]$T{$a, $b})))`},
	{"once atomic", "", false, `calls := 0
	once := sync.OnceValue(func() $T { calls++; return $a })
	once()
	var ap atomic.Pointer[$T]
	was := ap.Load() == nil
	x, y := $T($a), $T($b)
	ap.Store(&x)
	sw := ap.CompareAndSwap(&x, &y)
	old := ap.Swap(&x)
	return fmt.Sprint(once(), calls, was, sw, *old, *ap.Load())`},
	{"pull", "", false, `l := &List[$T]{}
	l.Push($a)
	l.Push($b)
	l.Push($c)
	next, stop := iter.Pull(l.Iter())
	v1, ok1 := next()
	v2, _ := next()
	stop()
	v3, ok3 := next()
	n2, stop2 := iter.Pull2(l.Indexed())
	defer stop2()
	i, v, ok := n2()
	return fmt.Sprint(v1, ok1, v2, v3, ok3, i, v, ok)`},
	{"reflect", "", false, `return fmt.Sprint(reflect.TypeFor[$T](), reflect.TypeFor[$T]().Kind(), reflect.TypeOf(Some[$T]($a)).Name(), reflect.TypeOf(PairOf[$T, int]($a, 1)).NumField(), reflect.ValueOf(Zero[$T]()).IsValid(), reflect.TypeFor[Pair[$T, string]]().String())`},
	{"nil and grow", "", false, `type L []$T
	var s L
	g := Grow(s, $a, $b)
	h := Grow(g[:1], $c)
	d, n := CopyInto(make(L, 1), g)
	type M map[string]$T
	m := M{"k": $a, "j": $b}
	return fmt.Sprint(IsNil(s), IsNil(g), IsNil(L{}), IsNil[[]$T](nil), g, h, d, n, Wipe(m), len(m), cap(Grow(make(L, 0, 4), $a)))`},
	{"slices more", "C", false, `xs := []$T{$a, $a, $b, $c, $c}
	cs := slices.Compact(slices.Clone(xs))
	var chunks [][]$T
	for ch := range slices.Chunk(xs, 2) {
		chunks = append(chunks, ch)
	}
	return fmt.Sprint(cs, slices.Equal(xs, cs), slices.Equal(cs, cs), chunks, cmp.Or[$T]($a, $b) == $T($a), slices.ContainsFunc(xs, func(v $T) bool { return v == $T($b) }), maps.Equal(map[string]$T{"k": $a}, map[string]$T{"k": $a}), len(maps.Clone(map[$T]int{$a: 1, $b: 2})), unique.Make[$T]($a) == unique.Make[$T]($a), unique.Make[$T]($a) == unique.Make[$T]($b), unique.Make[$T]($c).Value())`},
}

var fixed = []tmpl{
	{"pointer method constraint", "", false, `c := Make[Cfg]("x")
	f := Make[Flag, *Flag]("on")
	all := MakeAll[Cfg]("a", "b")
	return fmt.Sprintf("%+v %+v %+v", c, f, all)`},
	{"self constraint", "", false, `return fmt.Sprint(IndexEq([]Pt{{1, 2}, {3, 4}}, Pt{3, 9}), IndexEq([]MyInt{1, 3, 4}, MyInt(6)), IndexEq([]Pt{}, Pt{}), SortL([]Pt{{5, 5}, {1, 1}, {2, 0}}), SortL([]MyInt{1, 3, 2}))`},
	{"key constraint", "", false, `s, n := CountBy([]Pt{{1, 2}, {3, 4}, {1, 2}})
	s2, n2 := CountBy([]MyInt{3, 3, 1})
	s3, n3 := CountBy([]time.Duration{time.Second, 1000 * time.Millisecond})
	return fmt.Sprint(s, n, s2, n2, s3, n3)`},
	{"chars", "", false, `b := []byte("abc")
	c := Bytes(b)
	c[0] = 'z'
	s := "abc"
	d := Bytes(s)
	d[0] = 'z'
	return fmt.Sprint(Bytes("hi"), Bytes([]byte{1, 2}), Text([]byte("ab")), Text(Str("cd")), CharAt("xyz", 1), CharAt([]byte("xyz"), 2), Size(Str("héllo")), Cut("hello", 2), Cut([]byte("hello"), 3), string(Cut(Str("abc"), 1)), string(b), s, string(d))`},
	{"ints", "", false, `_, err := Safe(func() int { z := 0; return Div(1, z) })
	return fmt.Sprint(Shl(1, 3), Shl(uint8(1), 9), Shl(int8(1), 7), Shl[int64](1, 40), Div(7, 2), Div(-7, 2), Mod(-7, 3), Mod(uint8(250), 7), Neg(int8(-128)), Neg(uint8(1)), Fact(5), Fact(uint8(6)), Fact[int64](20), Div(MyInt(9), 2), err)`},
	{"errors as", "", false, `var err error = fmt.Errorf("wrap: %w", &MyErr{7})
	me, ok := AsErr[*MyErr](err)
	_, ok2 := AsErr[ValErr](err)
	ve, ok3 := AsErr[ValErr](fmt.Errorf("w %w", ValErr{"v"}))
	none, ok4 := AsErr[*MyErr](errors.New("plain"))
	return fmt.Sprint(me, ok, ok2, ve, ok3, none == nil, ok4)`},
	{"alias", "", false, `t := MakeTwin("x")
	var p Pair[string, string] = t
	u := Twin[int]{1, 2}
	return fmt.Sprintf("%v %v %+v %T %v", t, p == t, u.Swap(), u, First(u))`},
	{"instantiated func values", "", false, `f := Max[int]
	g := Map[int, string]
	h := Zero[*Pt]
	k := (*Stack[string]).Push
	var s Stack[string]
	k(&s, "a")
	m := Stack[string].Len
	return fmt.Sprint(f(1, 5, 2), g([]int{1}, func(i int) string { return fmt.Sprint(i + 1) }), h() == nil, m(s), s.xs)`},
	{"struct of generics zero", "", false, `var t struct {
		p Pair[int, string]
		o Opt[Pt]
		s Stack[MyInt]
		b *Box[int]
	}
	return fmt.Sprintf("%+v", t)`},
	{"method values in a map", "", false, `var s Stack[int]
	ops := map[string]func(int){"push": s.Push}
	ops["push"](4)
	ops["push"](5)
	pop := s.Pop
	v, _ := pop()
	return fmt.Sprint(v, s.Len())`},
	{"interface slice", "", false, `cs := []Container[int]{&Stack[int]{}, &List[int]{}}
	for i, c := range cs {
		c.Push(i)
		c.Push(i + 10)
	}
	return fmt.Sprint(cs[0].Len(), cs[1].(*List[int]).All())`},
	{"arr in stack", "", false, `a := Arr{[2]int{1, 2}, 1}
	var s Stack[Arr]
	s.Push(a)
	a.a[0] = 99
	p := s.Peek()
	p.a[1] = 77
	v, _ := s.Pop()
	v.a[0] = 55
	s.Push(v)
	w := s.xs[0]
	w.a[1] = 33
	return fmt.Sprint(a, p, v, w, s.xs)`},
	{"arr in box table opt pair", "", false, `a := Arr{[2]int{1, 2}, 1}
	b := NewBox(a)
	a.a[0] = 9
	g := b.Get()
	g.a[1] = 8
	b.Put("k", g)
	g.a[0] = 7
	l, _ := b.Lookup("k")
	l.a[1] = 6
	t := NewTable[string, Arr]()
	t.Put("k", l)
	l.n = 50
	tv, _ := t.Get("k")
	tv.a[0] = 5
	o := Some(tv)
	tv.a[1] = 4
	ov := o.OrElse(Arr{})
	ov.a[0] = 3
	p := PairOf(ov, ov)
	ov.a[1] = 2
	q := p.Swap()
	q.First.a[0] = 1
	f, sd := p.Both()
	f.a[0] = -1
	return fmt.Sprint(a, b.Get(), g, l, t.Or("k", Arr{}), tv, o, ov, p, q, f, sd, b.m)`},
	{"arr through funcs", "", false, `xs := []Arr{{[2]int{1, 2}, 1}, {[2]int{3, 4}, 2}}
	ys := Map(xs, func(v Arr) Arr { v.a[0] += 10; return v })
	zs := Filter(xs, func(v Arr) bool { v.a[1] = 0; return true })
	zs[0].a[0] = 99
	r := Reduce(xs, Arr{}, func(acc Arr, v Arr) Arr { acc.a[0] += v.a[0]; acc.a[1] += v.a[1]; return acc })
	id := Ident(xs[0])
	id.a[0] = 50
	ap := Apply(xs[1], func(v Arr) Arr { v.a[0]++; return v }, func(v Arr) Arr { v.a[1]--; return v })
	m, _ := Memo(func(k int) Arr { return xs[k] })
	m0 := m(0)
	m0.a[0] = 70
	rep := Repeat(xs[0], 2)
	rep[0].a[0] = 80
	ch := make(chan Arr, 2)
	ch <- xs[0]
	xs[0].a[1] = 60
	got := Drain(ch)
	return fmt.Sprint(xs, ys, zs, r, id, ap, m(0), m0, rep, got)`},
	{"arr zip swap mutate", "", false, `a, b := Arr{[2]int{1, 2}, 1}, Arr{[2]int{3, 4}, 2}
	Swap(&a, &b)
	old := Mutate(&a, b)
	old.a[0] = 9
	c, cp := CopyOf(a)
	c.a[0] = 8
	cp.a[1] = 7
	ps := Zip([]Arr{a, b}, []int{1, 2})
	ps[0].First.a[0] = 6
	as, _ := Unzip(ps)
	as[1].a[1] = 5
	tw := MakeTwin(a)
	tw.First.a[0] = 4
	e := Either(true, a, b)
	e.a[1] = 3
	l := &List[Arr]{}
	l.Push(a)
	all := l.All()
	all[0].a[0] = 2
	var out []Arr
	for v := range l.Iter() {
		v.a[1] = 1
		out = append(out, v)
	}
	return fmt.Sprint(a, b, old, c, *cp, ps, as, tw, e, l.All(), all, out)`},
	{"deep struct", "", false, `d := Deep{Arr{[2]int{1, 2}, 1}, [2]string{"a", "b"}}
	b := NewBox(d)
	d.in.a[0], d.tag[0] = 9, "z"
	g := b.Get()
	g.in.a[1], g.tag[1] = 8, "y"
	b.Set(g)
	g.in.a[0] = 7
	h := b.History()
	h[0].tag[0] = "h"
	w := Wrapper[Deep]{Box: *b, tag: "w"}
	w.Set(d)
	wv := w.Get()
	wv.in.a[0] = 6
	return fmt.Sprintf("%v %v %v %v %v %v %v", d, b.Get(), g, h, b.History(), w.Get(), wv)`},
	{"nan", "", false, `nan := math.NaN()
	s := Set[float64]{}
	s.Add(nan)
	s.Add(nan)
	s.Add(0.0)
	s.Add(math.Copysign(0, -1))
	xs := []float64{nan, 1, nan}
	p, q := PairOf(nan, 1), PairOf(nan, 1)
	return fmt.Sprint(len(s), Equal(nan, nan), Index(xs, nan), len(Uniq(xs)), IsZero(math.Copysign(0, -1)), p == q, Equal[any](nan, nan), Max(1, nan), Min(nan, 1), len(Sorted(xs)), cmp.Compare(nan, 1.0), Contains(xs, 1))`},
	{"uncomparable", "", false, `r1 := fmt.Sprint(Safe(func() bool { return Equal[any]([]int{1}, []int{1}) }))
	r2 := fmt.Sprint(Safe(func() bool { s := Set[any]{}; return s.Add(map[string]int{}) }))
	r3 := fmt.Sprint(Safe(func() int { return Index([]any{1, "a", Pt{1, 2}}, any(Pt{1, 2})) }))
	r4 := fmt.Sprint(Safe(func() bool { return PairOf[any, int]([]int{1}, 1) == PairOf[any, int]([]int{1}, 1) }))
	r5 := fmt.Sprint(Safe(func() bool { return Equal[any](Pt{1, 2}, &Pt{1, 2}) }))
	return r1 + "|" + r2 + "|" + r3 + "|" + r4 + "|" + r5`},
	{"runes", "", false, `return fmt.Sprint(Runes("héy"), Rev(Str("añb")), EachRune("aé"), Rev("") == "", Rev("ab\xffc"))`},
	{"local types", "", false, `return fmt.Sprint(Local(1), Local("s"), Local(Pt{1, 2}), LocalIface(MyInt(2)), LocalIface(time.Second))`},
	{"consts", "", false, `a1, a2, a3 := Consts[int]()
	b1, b2, b3 := Consts[float64]()
	c1, c2, c3 := Consts[uint8]()
	d1, d2, d3 := Consts[time.Duration]()
	return fmt.Sprint(a1, a2, a3, b1, b2, b3, c1, c2, c3, d1, d2, d3, Avg(1, 2, 4), Avg(1.5, 2), Avg[uint8](200, 100))`},
	{"func fields", "", false, `ops := []BinOp[int]{{"add", Add[int]}, {"mul", Mul[int]}, {"max", func(a, b int) int { return Max(a, b) }}}
	out := ""
	for _, o := range ops {
		fold := o.Fold
		out += fmt.Sprint(o.name, fold(2, 3, 4), " ")
	}
	table := map[string]func(...float64) float64{"sum": Sum[float64]}
	return out + fmt.Sprint(table["sum"](1.5, 2), BinOp[string]{"cat", Concat[string]}.Fold("a", "b", "c"))`},
	{"select", "", false, `ch := make(chan Pt, 1)
	s1, s2 := TrySend(ch, Pt{1, 2}), TrySend(ch, Pt{3, 4})
	v1, ok1 := TryRecv(ch)
	v2, ok2 := TryRecv(ch)
	close(ch)
	v3, ok3 := TryRecv(ch)
	return fmt.Sprint(s1, s2, v1, ok1, v2, ok2, v3, ok3)`},
}

var seconds = []targ{
	{"int", "int", "7", "8", "", ""},
	{"string", "string", `"u"`, `"w"`, "", ""},
	{"Pt", "Pt", "Pt{7, 8}", "Pt{9, 9}", "", ""},
	{"float64", "float64", "7.75", "8.5", "", "N"},
	{"uint8", "uint8", "7", "200", "", "N"},
	{"MyInt", "MyInt", "MyInt(7)", "MyInt(8)", "", "N"},
	{"Duration", "time.Duration", "7 * time.Hour", "8", "", "N"},
}

func has(flags, need string) bool {
	for _, c := range need {
		if !strings.ContainsRune(flags, c) {
			return false
		}
	}
	return true
}

func main() {
	skip := map[int]bool{}
	for _, a := range os.Args[1:] {
		if f, err := os.Open(a); err == nil {
			sc := bufio.NewScanner(f)
			for sc.Scan() {
				var n int
				if _, err := fmt.Sscan(sc.Text(), &n); err == nil {
					skip[n] = true
				}
			}
		}
	}
	lib, err := os.ReadFile("lib.go.txt")
	if err != nil {
		panic(err)
	}
	var out, calls strings.Builder
	out.WriteString("package main\n\nimport (\n\t\"cmp\"\n\t\"errors\"\n\t\"fmt\"\n\t\"iter\"\n\t\"maps\"\n\t\"math\"\n\t\"reflect\"\n\t\"slices\"\n\t\"sort\"\n\t\"strings\"\n\t\"sync\"\n\t\"sync/atomic\"\n\t\"time\"\n\t\"unique\"\n)\n\nvar _ = time.Second\nvar _ sync.Mutex\nvar _ atomic.Int64\nvar _ = unique.Make[int]\nvar _ = reflect.TypeOf\nvar _ = math.Pi\n")
	out.Write(lib)
	id := 0
	unit := func(label, body string) {
		id++
		if skip[id] {
			return
		}
		fmt.Fprintf(&out, "\nfunc u%05d() string {\n\t%s\n}\n", id, body)
		fmt.Fprintf(&calls, "\tshow(%d, %q, u%05d)\n", id, label, id)
	}
	from := 0
	fmt.Sscan(os.Getenv("FROM"), &from)
	for ti, tm := range tmpls {
		if ti < from {
			continue
		}
		for _, t := range targs {
			if !has(t.flags, tm.need) {
				continue
			}
			conv := t.typ + "("
			if strings.HasPrefix(t.typ, "*") {
				conv = "(" + t.typ + ")("
			}
			r := strings.NewReplacer("$T(", conv, "$T", t.typ, "$a", t.a, "$b", t.b, "$c", t.c)
			if !tm.two {
				unit(tm.name+" "+t.name, r.Replace(tm.body))
				continue
			}
			for _, u := range seconds {
				if tm.need == "N" && u.flags != "N" {
					continue
				}
				if tm.need != "N" && u.flags == "N" {
					continue
				}
				r2 := strings.NewReplacer("$T(", conv, "$ua", u.a, "$ub", u.b, "$U", u.typ, "$T", t.typ, "$a", t.a, "$b", t.b, "$c", t.c)
				unit(tm.name+" "+t.name+" "+u.name, r2.Replace(tm.body))
			}
		}
	}
	if from > 0 {
		for _, f := range fixed {
			unit(f.name, f.body)
		}
	}
	out.WriteString("\nfunc main() {\n" + calls.String() + "}\n")
	fmt.Print(out.String())
}
