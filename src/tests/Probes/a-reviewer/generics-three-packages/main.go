// gen13 writes the main package of a three-package generics program: the declarations live in genx/lib and genx/mid
// (folder t), main instantiates them with its own types, lib's types and standard library types.
// usage: gen13 [skipfile...] > main.go ; a skip file holds one unit id per line to leave out.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// flags: C comparable, O ordered, N number, S String(), L Label(), J ~int with String(), E Equal(T)
type targ struct{ name, typ, a, b, c, flags string }

var targs = []targ{
	{"int", "int", "3", "1", "2", "CON"},
	{"string", "string", `"b"`, `"a"`, `"c"`, "CO"},
	{"MyInt", "MyInt", "MyInt(3)", "MyInt(1)", "MyInt(2)", "CONSJE"},
	{"Pt", "Pt", "Pt{3, 4}", "Pt{1, 2}", "Pt{5, 6}", "CSLE"},
	{"Arr", "Arr", "Arr{[2]int{3, 4}, 1}", "Arr{[2]int{1, 2}, 2}", "Arr{n: 3}", "C"},
	{"*Pt", "*Pt", "pa", "pb", "pc", "CSL"},
	{"Op", "Op", "opA", "opB", "opC", "S"},
	{"Own", "Own", `Own{lib.Base{Name: "a"}, 3}`, `Own{lib.Base{Name: "b"}, 1}`, `Own{Rank: 2}`, "CSL"},
	{"*Own", "*Own", "oa", "ob", "oc", "CSL"},
	{"lib.ID", "lib.ID", "lib.ID(3)", "lib.ID(11)", "lib.ID(2)", "CONSJE"},
	{"lib.Point", "lib.Point", "lib.Point{3, 4}", "lib.Point{1, 2}", "lib.Point{}", "CSL"},
	{"lib.Grid", "lib.Grid", "lib.Grid{Cells: [2]int{3, 4}, N: 1}", "lib.Grid{Cells: [2]int{1, 2}}", "lib.Grid{N: 3}", "C"},
	{"*lib.Base", "*lib.Base", "ba", "bb", "bc", "CSL"},
	{"lib.Handler", "lib.Handler", "hA", "hB", "hC", "S"},
	{"mid.Rec", "mid.Rec", `mid.Rec{Base: lib.Base{Name: "r"}, Code: 3}`, `mid.Rec{Code: 1}`, `mid.Rec{Base: lib.Base{Name: "t"}}`, "CSL"},
	{"mid.Level", "mid.Level", "mid.Level(3)", "mid.Level(1)", "mid.Level(2)", "CONSJ"},
	{"Duration", "time.Duration", "3 * time.Second", "time.Millisecond", "2 * time.Minute", "CONS"},
	{"*Buffer", "*bytes.Buffer", "bufA", "bufB", "bufC", "CS"},
	{"netip.Addr", "netip.Addr", "ipA", "ipB", "ipC", "CS"},
	{"lib.Pair", "lib.Pair[int, string]", `lib.Pair[int, string]{3, "x"}`, `lib.Pair[int, string]{1, "y"}`, `lib.Pair[int, string]{}`, "C"},
	{"lib.Opt", "lib.Opt[Pt]", "lib.Some(Pt{3, 4})", "lib.None[Pt]()", "lib.Some(Pt{})", "C"},
}

var seconds = []targ{
	{"string", "string", `"u"`, `"w"`, "", ""},
	{"lib.Point", "lib.Point", "lib.Point{7, 8}", "lib.Point{9, 9}", "", ""},
	{"*Own", "*Own", "oa", "ob", "", ""},
	{"Duration", "time.Duration", "7 * time.Hour", "8", "", ""},
}

type tmpl struct {
	name, need string
	two        bool
	body       string
}

var tmpls = []tmpl{
	{"box", "", false, `b := lib.NewBox[$T]($a)
	get := b.Get
	b.Set($b)
	set := b.Set
	set($c)
	b.Put("k", $a).Put("j", $b)
	v, ok := b.Lookup("k")
	z, ok2 := b.Lookup("none")
	b.OnRun(func(v $T) $T { return v })
	b.Tag = "t"
	c := *b
	c.Set($a)
	return fmt.Sprint(get(), b.Get(), b.History(), v, ok, z, ok2, b.Run(), len(c.History()), len(b.History()), b.Tag, b.Update(), b.Update(lib.Ident[$T]))`},
	{"stack method expressions", "", false, `var s lib.Stack[$T]
	_, ok0 := s.Pop()
	s.Push($a)
	push := s.Push
	push($b)
	(*lib.Stack[$T]).Push(&s, $c)
	n := lib.Stack[$T].Len(s)
	peek := lib.Stack[$T].Peek
	top := peek(s)
	pop := (*lib.Stack[$T]).Pop
	v1, ok1 := pop(&s)
	items := s.PushAll($a, $a).Items
	return fmt.Sprint(ok0, n, top, v1, ok1, s.Len(), items(), len(s.PushAll().Items()))`},
	{"container interface from lib", "", false, `c := lib.NewContainer[$T](false)
	d := lib.NewContainer[$T](true)
	n1 := lib.Fill(c, $a, $b)
	n2 := lib.Fill[$T](d, $c)
	d.Push($a)
	out := ""
	for _, x := range []lib.Container[$T]{c, d, &ring[$T]{}} {
		switch v := x.(type) {
		case *lib.Stack[$T]:
			out += fmt.Sprint("stack", v.Items())
		case *lib.List[$T]:
			out += fmt.Sprint("list", v.All(), lib.Collect(v.Iter()))
		default:
			out += fmt.Sprint("other", lib.Fill(v, $b))
		}
	}
	_, isList := c.(*lib.List[$T])
	push := d.Push
	push($b)
	return fmt.Sprint(n1, n2, out, isList, d.Len())`},
	{"source interface through mid", "", false, `src := lib.From[$T]($a, $b, $c)
	v, ok := src.Next()
	next := src.Next
	w, _ := next()
	rest := src.Rest()
	tail := mid.Drain(src)
	z, ok2 := src.Next()
	var s2 lib.Source[$T] = &ring[$T]{vs: []$T{$c, $a}}
	return fmt.Sprint(v, ok, w, rest, tail, z, ok2, s2.Rest(), mid.Drain(s2), drainAll($T($a), $T($b)), len(drainAll[$T]()))`},
	{"func values across", "", false, `xs := []$T{$a, $b, $c}
	other := $T($b)
	swap := func($T) $T { return other }
	ss := lib.Map(xs, func(v $T) string { return fmt.Sprint(v) })
	id := lib.Map(xs, lib.Ident[$T])
	n := lib.Reduce(xs, 0, func(n int, v $T) int { return n + len(fmt.Sprint(v)) })
	keep := lib.Filter(xs, func(v $T) bool { return len(fmt.Sprint(v)) > 2 })
	f := lib.Compose(swap, func(v $T) string { return fmt.Sprint("<", v, ">") })
	return fmt.Sprint(ss, id, n, len(keep), lib.Apply[$T]($a), lib.Apply($T($a), swap), lib.Apply($T($c), swap, lib.Ident[$T]), f($c), lib.Repeat[$T]($c, 2), strs(xs...), len(strs[$T]()))`},
	{"opt", "", false, `s, n := lib.Some[$T]($a), lib.None[$T]()
	other := $T($c)
	f := func($T) $T { return other }
	v, err := s.Unwrap()
	z, err2 := n.Unwrap()
	last := lastOf($T($a), $T($b))
	return fmt.Sprint(s.OrElse($b), n.OrElse($b), s.Then(f).OrElse($b), n.Then(f).IsSome(), v, err, z, err2, errors.Is(err2, lib.ErrEmpty), last.OrElse($c), lastOf[$T]().IsSome())`},
	{"pair twin zip", "", false, `p := lib.PairOf[$T, int]($a, 7)
	q := p.Swap()
	p.SetFirst($b)
	pp := &p
	pp.SetFirst($c)
	a, n := p.Both()
	both := q.Both
	n2, a2 := both()
	tw := lib.MakeTwin[$T]($a)
	var asPair lib.Pair[$T, $T] = tw
	zs := lib.Zip([]$T{$a, $b}, []string{"p"})
	return fmt.Sprint(a, n, n2, a2, lib.First(q), tw.Second, asPair.First, len(zs), zs[0].First, pairs("k", $T($a), $T($b))[1].Second)`},
	{"table memo", "", false, `t := lib.NewTable[string, $T]()
	t.Put("x", $a)
	t.Put("y", $b)
	t.Put("x", $c)
	v, ok := t.Get("x")
	z, ok2 := t.Get("none")
	calls := 0
	m, misses := lib.Memo(func(k string) $T { calls++; return t.Or(k, $b) })
	m("x")
	m("x")
	m("q")
	var vals []$T
	t.Each(func(k string, v $T) { vals = append(vals, v) })
	ps := t.Pairs()
	return fmt.Sprint(v, ok, z, ok2, t.Or("none", $a), t.Keys(), vals, len(ps), ps[1].Second, calls, misses())`},
	{"describe safe must", "", false, `v, err := lib.Safe(func() $T { return $a })
	w, err2 := lib.Safe(func() $T { panic("boom") })
	m := lib.Must[$T]($b, nil)
	_, err3 := lib.Safe(func() $T { return lib.Must[$T]($c, errors.New("bad")) })
	return fmt.Sprint(lib.Describe[$T]($a), "; ", lib.Describe($T($b)), "; ", v, err, w, err2, m, err3)`},
	{"describe zero", "", false, `return lib.Describe(lib.Zero[$T]())`},
	{"embedded in main", "", false, `sh := Shelf[$T]{Box: *lib.NewBox[$T]($a), label: "s"}
	sh.Set($b)
	ps := &sh
	ps.Set($c)
	cp := sh
	cp.Set($a)
	get := sh.Get
	ct := Counted[$T]{Stack: &lib.Stack[$T]{}}
	ct.Push($a)
	ct.PushAll($b, $c)
	var c lib.Container[$T] = &ct
	c.Push($a)
	return fmt.Sprint(sh.Describe(), get(), sh.History(), len(cp.History()), ps.Box.Get(), ct.pushes, ct.Len(), ct.Peek(), c.Len(), ct.Items())`},
	{"mid registry queue", "", false, `r := mid.NewRegistry[$T]($a, "n1", "n2")
	r.Set($b)
	desc := r.Describe
	r.Set($c)
	var q mid.Queue[$T]
	q.Push($a)
	q.Push($b)
	v, ok := q.Pop()
	q.Push($c)
	w, _ := q.Pop()
	c := mid.NewQueue[$T]($a, $b)
	c.Push($c)
	_, isQ := c.(*mid.Queue[$T])
	return fmt.Sprint(desc(), r.Get(), r.History(), r.Names, v, ok, w, q.Len(), c.Len(), isQ)`},
	{"mid wrappers", "", false, `other := $T($b)
	b := mid.Boxed[$T]($a, func($T) $T { return other }, lib.Ident[$T])
	ps := mid.PairUp[$T]($a, $b, $c)
	lift := mid.Lift(func(v $T) string { return fmt.Sprint(v, "!") })
	w := mid.Wrap[$T]($c)
	p, err := w.Unwrap()
	return fmt.Sprint(b.Get(), b.History(), len(ps), ps[0].Second, lift(lib.Some[$T]($a)).OrElse("none"), lift(lib.None[$T]()).OrElse("none"), p.First, p.Second.Get(), err)`},
	{"local slice map fn types", "", false, `type L []$T
	type M map[string]$T
	s := L{$a, $b}
	c := lib.Clone(s)
	c[0] = $c
	last, ok := lib.Last(c)
	_, none := lib.Last(L(nil))
	m := M{"k": $a, "j": $b}
	other := $T($b)
	var f lib.Fn[$T] = func($T) $T { return other }
	g := lib.Fn[$T](lib.Ident[$T]).Twice()
	return fmt.Sprint(s, c, last, ok, none, lib.SortedKeys(m), f.Twice()($a), g($c))`},
	{"type names", "", false, `return fmt.Sprintf("%T|%T|%T|%T|%T|%T|%T|%T|%T|%T", lib.Pair[$T, int]{}, &lib.Stack[$T]{}, lib.Opt[$T]{}, lib.Fn[$T](nil), lib.NewBox[$T]($a), lib.NewTable[string, $T](), Shelf[$T]{}, &mid.Queue[$T]{}, lib.From[$T](), lib.NewContainer[$T](true))`},
	{"nested", "", false, `t := lib.NewTable[string, lib.Opt[$T]]()
	t.Put("s", lib.Some[$T]($a))
	got, _ := t.Get("s")
	miss, ok := t.Get("zz")
	var st lib.Stack[lib.Pair[$T, int]]
	st.Push(lib.PairOf[$T, int]($b, 2))
	top, _ := st.Pop()
	empty, ok2 := st.Pop()
	inner := lib.NewBox(lib.NewBox[$T]($c))
	l := &lib.List[*lib.Box[$T]]{}
	l.Push(boxOf[$T]($b, $a))
	return fmt.Sprint(got.OrElse($b), miss.OrElse($c), ok, top.First, empty.Second, ok2, inner.Get().Get(), l.All()[0].Get(), l.All()[0].History())`},
	{"comparable", "C", false, `xs := []$T{$a, $b, $c, $a}
	s := lib.Set[$T]{}
	a1, a2 := s.Add($a), s.Add($a)
	d := lib.Dict[$T, int]{$a: 1}
	d[$b]++
	g := lib.Group(xs, func(v $T) bool { return v == $T($a) })
	p, q := lib.PairOf[$T, int]($a, 1), lib.PairOf[$T, int]($a, 1)
	t := lib.NewTable[$T, string]()
	t.Put($a, "a")
	t.Put($b, "b")
	t.Put($a, "again")
	return fmt.Sprint(lib.Equal[$T]($a, $a), lib.Equal[$T]($a, $b), lib.Index(xs, $T($c)), len(lib.Uniq(xs...)), lib.IsZero[$T]($a), lib.IsZero(lib.Zero[$T]()), a1, a2, s.Has($b), d.Has($a), d.Size(), len(g[true]), p == q, lib.Equal(p, q), lib.Some[$T]($a) == lib.Some[$T]($a), len(t.Keys()), t.Or($c, "def"))`},
	{"ordered", "O", false, `xs := []$T{$a, $b, $c}
	var t *lib.Tree[$T]
	for _, v := range append(xs, $b) {
		t = t.Insert(v)
	}
	var out []$T
	t.Walk(func(v $T) { out = append(out, v) })
	ps := []lib.Pair[$T, string]{{$a, "a"}, {$b, "b"}, {$c, "c"}}
	by := lib.SortBy(ps, func(p lib.Pair[$T, string]) $T { return p.First })
	big := biggest(xs...)
	return fmt.Sprint(lib.Max[$T]($a, $b, $c), lib.Max($T($b)), lib.Min[$T]($a, $b), lib.Sorted(xs), xs, out, by[0].Second, by[2].Second, big.First, big.Second, mid.Largest[$T]($a, $c), lib.SortedKeys(map[$T]int{$a: 1, $b: 2}), cmp.Compare[$T]($a, $b))`},
	{"numbers", "N", false, `c := lib.Counter[$T]($b)
	c()
	n := lib.Num[$T]{$a}
	n.Inc()
	inc := n.Inc
	inc()
	v := lib.Vec[$T]{$a, $b, $b}
	return fmt.Sprint(lib.Sum[$T]($a, $b, $b), lib.Sum[$T](), c(), n.Plus(lib.Num[$T]{$b}).V, n.As(), v.Sum(), v.Map(func(x $T) $T { return x + x }), lib.Scale[$T]($a, 2.5), lib.Convert[$T, float64]($a), lib.Convert[$T, uint8]($b), lib.Convert[int, $T](7))`},
	{"stringer", "S", false, `n := lib.Named[$T]{$a}
	title := n.Title
	return fmt.Sprint(lib.Join[$T]($a, $b, $c), lib.Join[$T](), n.Title(), title(), mid.Strings[$T]($a, $b))`},
	{"method expression of the type argument", "S", false, `return fmt.Sprint(lib.Map([]$T{$a, $b}, $T.String))`},
	{"keyed in mid and main", "CS", false, `order, n := mid.Count[$T]($a, $b, $a)
	return fmt.Sprint(order, n, keyCount[$T]($a, $b, $a, $c))`},
	{"labeled holder", "L", false, `h := lib.Holder[$T]{V: $a}
	show := h.Show
	show()
	ph := &h
	return fmt.Sprint(lib.Labels[$T]($a, $b), lib.Labels[$T](), h.Show(), ph.Show(), show(), lib.Describe[$T]($c), mid.Both[lib.ID, $T](4, $b))`},
	{"stringer and labeled", "SL", false, `return mid.Both[$T, $T]($a, $c) + mid.Both($T($b), lib.Point{1, 1})`},
	{"stringer int", "J", false, `return fmt.Sprint(lib.Tag[$T]($a), lib.Tag($T($b)), lib.Map([]$T{$a, $c}, lib.Tag[$T]))`},
	{"self equal", "E", false, `return fmt.Sprint(lib.IndexEq([]$T{$a, $b, $c}, $T($c)), lib.IndexEq[$T](nil, $a))`},
	{"two type arguments", "", true, `xs := []$T{$a, $b, $c}
	us := lib.Map(xs, func($T) $U { return $ua })
	ps := lib.Map(xs, func(v $T) lib.Pair[$T, $U] { return lib.PairOf(v, $U($ub)) })
	t := lib.NewTable[string, lib.Pair[$T, $U]]()
	t.Put("p", ps[0])
	got, ok := t.Get("p")
	var x any = ps[1]
	_, isP := x.(lib.Pair[$T, $U])
	_, isQ := x.(lib.Pair[$U, int])
	return fmt.Sprintf("%v %v %v %v %v %v %T", us, got.Second, ok, isP, isQ, len(pairs($T($a), $U($ua), $U($ub))), ps)`},
}

var fixed = []tmpl{
	{"aliases of instantiations", "", false, `var b IntBox
	b.Set(4)
	mb := mid.IntBox{Tag: "m"}
	mb.Set(5)
	var same *lib.Box[int] = &mb
	sp := mid.StrPair{"a", "b"}
	d := DurOpt(lib.Some(time.Second))
	pp := PtPair{Pt{1, 2}, pa}
	return fmt.Sprintf("%v %v %v %v %v %v %T %T %T", b.Get(), b.History(), same.Get(), sp.Swap(), d.OrElse(0), pp.Second.X, b, sp, d)`},
	{"pointer method constraint", "", false, `c := lib.Make[Cfg]("x")
	d := lib.Make[Cfg, *Cfg]("yy")
	xs := []Own{{Rank: 1}, {Rank: 2}}
	n := hitAll(xs)
	n += hitAll[Own](xs)
	return fmt.Sprintf("%+v %+v %d %d", c, d, n, xs[1].Hits())`},
	{"type embedding a lib type", "", false, `o := Own{lib.Base{Name: "n"}, 1}
	o.Hit()
	hit := o.Hit
	hit()
	h := lib.Holder[*Own]{V: &o}
	hv := lib.Holder[Own]{V: o}
	o.Name = "changed"
	r := mid.Rec{Base: lib.Base{Name: "rec"}, Code: 2}
	hr := lib.Holder[*mid.Rec]{V: &r}
	r.Hit()
	label := lib.Base.Label
	return fmt.Sprint(h.Show(), hv.Show(), h.Show(), o.Hits(), lib.Labels(o, o), lib.Labels(&o, &o), hr.Show(), hr.V.Hits(), label(o.Base), lib.Describe(o), lib.Describe(&r))`},
	{"std types", "", false, `b := lib.NewBox(bytes.NewBufferString("x"))
	b.Get().WriteString("y")
	b.Update(func(buf *bytes.Buffer) *bytes.Buffer { buf.WriteByte('!'); return buf })
	ips := []netip.Addr{ipA, ipB, ipC}
	sorted := lib.SortBy(ips, func(a netip.Addr) string { return a.String() })
	slices.SortFunc(ips, netip.Addr.Compare)
	n := lib.Num[time.Duration]{time.Second}
	n.Inc()
	return fmt.Sprint(b.Get(), len(b.History()), sorted, ips, lib.Map(ips, netip.Addr.Is4), len(lib.Uniq(ipA, ipB, ipA)), lib.Sum(time.Second, time.Minute), lib.Max(time.Hour, time.Minute), n.V, lib.Join(time.Second, time.Millisecond), lib.Describe(ipC), lib.Describe(time.Second))`},
	{"instantiated function values", "", false, `f := lib.Max[int]
	g := lib.Map[int, string]
	h := lib.Zero[*Pt]
	k := (*lib.Stack[string]).Push
	var s lib.Stack[string]
	k(&s, "a")
	m := lib.Stack[string].Len
	fs := []func(...MyInt) MyInt{lib.Sum[MyInt]}
	return fmt.Sprint(f(1, 5, 2), g([]int{1}, func(i int) string { return fmt.Sprint(i + 1) }), h() == nil, m(s), s.Items(), fs[0](1, 2))`},
	{"main implements lib interfaces", "", false, `r := &ring[Pt]{}
	n := lib.Fill[Pt](r, Pt{1, 2}, Pt{3, 4})
	got := mid.Drain[Pt](r)
	var c lib.Container[int] = &ring[int]{}
	c.Push(1)
	cs := []lib.Container[int]{c, &lib.Stack[int]{}, &lib.List[int]{}, mid.NewQueue(1, 2, 3)}
	total := 0
	for _, x := range cs {
		total += lib.Fill(x, 7)
	}
	return fmt.Sprint(n, got, r.Rest(), total)`},
	{"method values in a map", "", false, `var s lib.Stack[int]
	ops := map[string]func(int){"push": s.Push}
	ops["push"](4)
	ops["push"](5)
	pop := s.Pop
	v, _ := pop()
	return fmt.Sprint(v, s.Len())`},
	{"zero struct of lib generics", "", false, `var t struct {
		p lib.Pair[int, string]
		s lib.Stack[MyInt]
		b *lib.Box[int]
		q mid.Queue[Pt]
	}
	t.q.Push(Pt{1, 2})
	return fmt.Sprintf("%+v %v %v %v", t.p, t.s.Len(), t.b == nil, t.q.Len())`},
	{"zero array inside lib generic", "", false, `g, err := lib.None[lib.Grid]().Unwrap()
	g.Cells[1] = 7
	a := lib.Zero[lib.Pair[Arr, int]]()
	a.First.a[0] = 5
	return fmt.Sprint(g, err, a)`},
}

func conv(typ string) string {
	if strings.HasPrefix(typ, "*") {
		return "(" + typ + ")("
	}
	return typ + "("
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
			f.Close()
		}
	}
	pre, err := os.ReadFile("pre.go.txt")
	if err != nil {
		panic(err)
	}
	var out, calls strings.Builder
	out.Write(pre)
	id := 0
	unit := func(label, body string) {
		id++
		if skip[id] {
			return
		}
		fmt.Fprintf(&out, "\nfunc u%05d() string {\n\t%s\n}\n", id, body)
		fmt.Fprintf(&calls, "\tshow(%d, %q, u%05d)\n", id, label, id)
	}
	for _, tm := range tmpls {
		for _, t := range targs {
			if !has(t.flags, tm.need) {
				continue
			}
			if !tm.two {
				r := strings.NewReplacer("$T.String", strings.TrimSuffix(conv(t.typ), "(")+".String", "$T(", conv(t.typ), "$T", t.typ, "$a", t.a, "$b", t.b, "$c", t.c)
				unit(tm.name+" "+t.name, r.Replace(tm.body))
				continue
			}
			for _, u := range seconds {
				r := strings.NewReplacer("$T(", conv(t.typ), "$U(", conv(u.typ), "$ua", u.a, "$ub", u.b, "$U", u.typ, "$T", t.typ, "$a", t.a, "$b", t.b, "$c", t.c)
				unit(tm.name+" "+t.name+" "+u.name, r.Replace(tm.body))
			}
		}
	}
	for _, f := range fixed {
		unit(f.name, f.body)
	}
	out.WriteString("\nfunc main() {\n" + calls.String() + "}\n")
	fmt.Print(out.String())
}
