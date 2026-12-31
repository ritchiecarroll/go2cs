package main

import "fmt"

// Methods named like a member of golib's pointer type. Go calls the method of table through a pointer, whatever
// the pointer is: a local, a parameter, the receiver, a field, an element or a result, in a function literal and
// outside one.

type table struct{ rows int }

func (t *table) GoValue() string { return fmt.Sprint("GoValue of ", t.rows) }

func (t *table) IsPinnedAt(address uintptr) bool { return address == 7 && t.rows > 0 }

func (t *table) IsOrderTokenAt(address uintptr) bool { return address == 7 && t.rows > 0 }

func (t *table) ReadPointerWord() uintptr { return uintptr(t.rows) }

func (t *table) ExchangePointerWord(word uintptr) uintptr {
	old := t.rows
	t.rows = int(word)

	return uintptr(old)
}

func (t *table) CompareExchangePointerWord(old, word uintptr) bool {
	if t.rows != int(old) {
		return false
	}

	t.rows = int(word)

	return true
}

func (t *table) OnHeaderStore() string { return fmt.Sprint("OnHeaderStore of ", t.rows) }

// The same names with a value receiver, and as a field and a package-level function.

type entry struct{ key string }

func (e entry) GoValue() string { return "GoValue of " + e.key }

func (e entry) ReadPointerWord() string { return "ReadPointerWord of " + e.key }

type holder struct {
	GoValue string
	table   *table
}

func IsPinnedAt(address uintptr) string { return fmt.Sprint("function IsPinnedAt ", address) }

// A property of the pointer type is called where the pointer points to a func: the methods are not the func.

type slot func() string

func (s *slot) Value() string { return "method Value of " + (*s)() }

func (s *slot) ValueSlot() string { return "method ValueSlot of " + (*s)() }

type plain func() string

func (p plain) Value() string { return "plain Value of " + p() }

type valuer interface{ Value() string }

type slotted struct {
	*slot
	name string
}

type goValuer interface{ GoValue() string }

// nested calls the methods through its receiver, in a function literal.
func (t *table) nested() {
	func() {
		fmt.Println("receiver in a literal:", t.GoValue(), t.IsPinnedAt(7), t.IsOrderTokenAt(7), t.ReadPointerWord())
	}()
	fmt.Println("receiver:", t.GoValue(), t.IsPinnedAt(7), t.IsOrderTokenAt(7), t.ReadPointerWord())
}

func throughParameter(t *table) {
	func() {
		fmt.Println("parameter in a literal:", t.GoValue(), t.IsPinnedAt(7), t.IsOrderTokenAt(7), t.ReadPointerWord(),
			t.ExchangePointerWord(5), t.CompareExchangePointerWord(5, 6), t.OnHeaderStore())
	}()
	fmt.Println("parameter:", t.GoValue(), t.ExchangePointerWord(8), t.CompareExchangePointerWord(8, 9), t.OnHeaderStore())
}

type plained struct{ *plain }

func throughFuncParameter(s *slot) {
	func() { fmt.Println("func pointer in a literal:", s.Value(), s.ValueSlot()) }()
	fmt.Println("func pointer:", s.Value(), s.ValueSlot())
}

func funcPointers() {
	s := slot(func() string { return "the func" })
	slotCopy := s
	p := &s
	throughFuncParameter(p)
	fmt.Println("variable and local:", s.Value(), p.Value(), (*slot).Value(p))

	m := p.Value
	fmt.Println("method value:", m())

	h := slotted{p, "h"}
	fmt.Println("embedded:", h.Value(), h.slot.Value(), (&h).Value())

	q := plain(func() string { return "the func" })
	fmt.Println("value receiver:", q.Value(), (&q).Value())

	for _, v := range []valuer{p, h, &h, q, &q} {
		fmt.Println("interface:", v.Value())
	}

	b := plained{&q}
	fmt.Println("embedded, value receiver:", b.Value(), b.plain.Value(), (&b).Value(), plained.Value(b))

	for _, v := range []interface{}{p, h, &h, q, &q, b, &b} {
		fmt.Println("asserted:", v.(valuer).Value())
	}

	fmt.Println("peers:", peerOf(p, &s), peerOf(p, &slotCopy), peerOf(&q, &q))
	fmt.Println("type parameter:", valueOf(p), valueOf(h), valueOf(&h), valueOf(q), valueOf(&q), valueOf(b), valueOf(&b))

	defer func(text string) { fmt.Println("deferred:", text) }(p.Value())
}

func valueOf[T valuer](v T) string { return v.Value() }

// peer names its own type parameter, so a pointer satisfies it through a class of its own in the converted code.
type peer[T interface{}] interface {
	Value() string
	Same(other T) bool
}

func (s *slot) Same(other *slot) bool { return s == other }

func (p *plain) Same(other *plain) bool { return p == other }

func peerOf[T peer[T]](v, w T) string { return fmt.Sprint(v.Value(), " ", v.Same(w), " ", v.Same(v)) }

// reached has methods named like golib's own extension methods over any pointer, which converted code calls.
type reached struct{ n int }

func (r *reached) DerefOrNull() string { return fmt.Sprint("DerefOrNull of ", r.n) }

func (r *reached) OrTypedNil() string { return fmt.Sprint("OrTypedNil of ", r.n) }

func (r *reached) Reinterpret() string { return fmt.Sprint("Reinterpret of ", r.n) }

func (r *reached) nilcheck() string { return fmt.Sprint("nilcheck of ", r.n) }

func (r *reached) self() *reached { return r }

func pointerExtensions() {
	r, none := &reached{5}, (*reached)(nil)
	fmt.Println("extensions:", r.DerefOrNull(), r.OrTypedNil(), r.Reinterpret(), r.nilcheck(), r.self() == r)

	func() { fmt.Println("in a literal:", r.DerefOrNull(), r.OrTypedNil(), r.nilcheck()) }()

	var held interface{} = r
	var typed interface{} = none
	back, ok := typed.(*reached)
	fmt.Println("held:", held == r, typed == nil, back == nil, ok, held.(interface{ OrTypedNil() string }).OrTypedNil())

	defer func() { fmt.Println("nil:", recover()) }()
	fmt.Println(none.nilcheck())
}

func goValueOf[T goValuer](v T) string { return v.GoValue() }

func pointerMembers() {
	p := &table{3}
	fmt.Println("local:", p.GoValue(), p.IsPinnedAt(7), p.IsOrderTokenAt(7), p.ReadPointerWord())
	fmt.Println("local, words:", p.ExchangePointerWord(4), p.CompareExchangePointerWord(4, 3), p.OnHeaderStore())
	throughParameter(&table{3})
	p.nested()

	var v table
	fmt.Println("variable:", v.GoValue(), v.IsPinnedAt(7), v.ExchangePointerWord(2), v.GoValue())

	h := holder{"field GoValue", p}
	q := &h
	fmt.Println("field:", h.GoValue, q.GoValue, h.table.GoValue(), q.table.GoValue(), IsPinnedAt(1))

	list := []*table{p}
	get := func() *table { return p }
	fmt.Println("element and result:", list[0].GoValue(), get().GoValue())

	m := p.GoValue
	x := (*table).GoValue
	fmt.Println("method value and expression:", m(), x(p))

	e := &entry{"k"}
	fmt.Println("value receiver:", e.GoValue(), e.ReadPointerWord(), entry{"j"}.GoValue())

	for _, g := range []goValuer{p, e, *e} {
		fmt.Println("interface:", g.GoValue())
	}

	for _, g := range []interface{}{p, e, *e} {
		fmt.Println("asserted:", g.(goValuer).GoValue())
	}

	fmt.Println("type parameter:", goValueOf(p), goValueOf(e), goValueOf(*e))

	funcPointers()
	pointerExtensions()

	defer func(text string) { fmt.Println("deferred:", text, p.GoValue()) }(p.GoValue())
	defer p.ExchangePointerWord(11)
}
