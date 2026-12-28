package main

import "fmt"

type inner struct {
	v int
	s []int
}

func (i *inner) bump() { i.v++ }

type node struct {
	v    int
	w    int
	s    []int
	next *node
	in   inner
	a    [3]int
	m    map[string]int
	name string
	any  any
}

type PT *node

type holder struct{ p *node }

var (
	steps int
	gnil  *node
)

func try(name string, f func()) {
	steps = 0
	defer func() { fmt.Println(name, "steps", steps, "recovered:", recover()) }()
	f()
	fmt.Println(name, "went on")
}

func (n *node) star()        { _ = *n; steps++ }
func (n *node) field()       { _ = n.v; steps++ }
func (n *node) nested()      { _ = n.in.v; steps++ }
func (n *node) slice()       { _ = n.in.s; steps++ }
func (n *node) pointer()     { _ = n.next; steps++ }
func (n *node) whole()       { _ = n.in; steps++ }
func (n *node) array()       { _ = n.a; steps++ }
func (n *node) element()     { _ = n.a[1]; steps++ }
func (n *node) sum()         { _ = n.v + n.w; steps++ }
func (n *node) compare()     { _ = n.v == 3; steps++ }
func (n *node) negate()      { _ = -n.v; steps++ }
func (n *node) paren()       { _ = (*n).v; steps++ }
func (n *node) convert()     { _ = int64(n.v); steps++ }
func (n *node) str()         { _ = n.name; steps++ }
func (n *node) toAny()       { _ = any(n.v); steps++ }
func (n *node) length()      { _ = len(n.s); steps++ }
func (n *node) arrayLength() { _ = len(n.a); steps++ }
func (n *node) guarded()     { _ = n != nil && n.v > 0; steps++ }
func (n *node) local()       { x := n.v; _ = x; steps++ }
func (n *node) localStar()   { x := *n; _ = x; steps++ }
func (n *node) localVar()    { var x = n.v; _ = x; steps++ }
func (n *node) localTyped()  { var x int = n.v; _ = x; steps++ }
func (n *node) localLater()  { var x int; x = n.v; _ = x; steps++ }
func (n *node) blankVar()    { var _ = n.v; steps++ }
func (n *node) blankVar2()   { var _, _ = n.v, n.w; steps++ }
func (n *node) tuple()       { _, _ = steps, n.v; steps++ }
func (n *node) tupleMixed()  { x := 0; _, x = n.v, 1; steps += x }
func (n *node) tupleDefine() { _, x := n.v, 1; steps += x }
func (n *node) used()        { x := n.v; steps++; fmt.Println(x) }
func (n *node) inIf() {
	if n.v > 0 {
	}
	steps++
}
func (n *node) inIfInit() {
	if x := n.v; true {
		_ = x
		steps++
	}
}
func (n *node) inSwitch() {
	switch n.v {
	}
	steps++
}
func (n *node) inSwitchDefault() {
	switch n.v {
	default:
		steps++
	}
}
func (n *node) inSwitchCases() {
	switch n.v {
	case 1:
	case 2:
	}
	steps++
}
func (n *node) inFor() {
	for i := n.v; i < 0; i++ {
	}
	steps++
}
func (n *node) closure()      { func() { _ = n.v; steps++ }(); steps++ }
func (n *node) closureStar()  { f := func() { _ = *n; steps++ }; f() }
func (n *node) deferred()     { defer func() { steps += 10 }(); _ = n.v; steps++ }
func (n *node) stored() *node { _ = n.v; steps++; return n }
func (n *node) set(v int)     { _ = *n; steps++; n.v = v }
func (n *node) repoint(o *node) {
	n = o
	_ = n.v
	steps++
}
func (n *node) order() { steps++; _ = n.v; steps++ }

func param(p *node)           { _ = p.v; steps++ }
func paramStar(p *node)       { _ = *p; steps++ }
func paramTwo(p, q *node)     { _ = p.v + q.v; steps++ }
func paramInt(p *int)         { _ = *p; steps++ }
func paramSlice(p *[]int)     { _ = *p; steps++ }
func paramString(p *string)   { _ = *p; steps++ }
func paramPointer(p **node)   { _ = *p; steps++ }
func paramPointer2(p **node)  { _ = **p; steps++ }
func paramFunc(p *func())     { _ = *p; steps++ }
func paramAny(p *any)         { _ = *p; steps++ }
func paramError(p *error)     { _ = *p; steps++ }
func paramMap(p *map[int]int) { _ = *p; steps++ }
func paramChan(p *chan int)   { _ = *p; steps++ }
func paramArray(p *[4]int)    { _ = *p; steps++ }
func paramNamed(p PT)         { _ = p.v; steps++ }
func paramNamedStar(p PT)     { _ = *p; steps++ }
func paramKeyword(ref *node)  { _ = ref.v; steps++ }
func paramShadow(p *node) {
	_ = p.v
	{
		p := &node{v: 3}
		_ = p.v
		steps++
	}
}
func paramGeneric[T any](p *T)      { _ = *p; steps++ }
func paramPointerCore[P *node](p P) { _ = (*p).v; steps++ }
func variadic(ps ...*node)          { _ = ps[0].v; steps++ }
func result() (p *node)             { _ = p.v; steps++; return }

func use(...any) {}

func addresses(p *node) {
	try("address", func() { x := &p.w; _ = x; steps++ })
}
func addrField(p *node)         { x := &p.w; _ = x; steps++ }
func addrBlank(p *node)         { _ = &p.w; steps++ }
func addrNested(p *node)        { x := &p.in.v; _ = x; steps++ }
func addrInner(p *node)         { x := &p.in; _ = x; steps++ }
func addrArray(p *node)         { x := &p.a; _ = x; steps++ }
func addrElement(p *node)       { x := &p.a[1]; _ = x; steps++ }
func addrMethod(p *node)        { f := p.in.bump; _ = f; steps++ }
func addrPassed(p *node)        { use(&p.w); steps++ }
func addrReturned(p *node) *int { return &p.w }
func addrGeneric[P *node](p P)  { x := &(*p).w; _ = x; steps++ }
func (n *node) addrReceiver()   { x := &n.w; _ = x; steps++ }

func main() {
	methods := []struct {
		name string
		f    func(*node)
	}{
		{"star", (*node).star}, {"field", (*node).field}, {"nested", (*node).nested}, {"slice", (*node).slice},
		{"pointer", (*node).pointer}, {"whole", (*node).whole}, {"array", (*node).array}, {"element", (*node).element},
		{"sum", (*node).sum}, {"compare", (*node).compare}, {"negate", (*node).negate}, {"paren", (*node).paren},
		{"convert", (*node).convert}, {"str", (*node).str}, {"toAny", (*node).toAny}, {"length", (*node).length},
		{"arrayLength", (*node).arrayLength}, {"guarded", (*node).guarded}, {"local", (*node).local},
		{"localStar", (*node).localStar}, {"localVar", (*node).localVar}, {"localTyped", (*node).localTyped},
		{"localLater", (*node).localLater}, {"blankVar", (*node).blankVar}, {"blankVar2", (*node).blankVar2},
		{"tuple", (*node).tuple}, {"tupleMixed", (*node).tupleMixed}, {"tupleDefine", (*node).tupleDefine},
		{"used", (*node).used}, {"inIf", (*node).inIf}, {"inIfInit", (*node).inIfInit}, {"inSwitch", (*node).inSwitch},
		{"inSwitchDefault", (*node).inSwitchDefault}, {"inSwitchCases", (*node).inSwitchCases},
		{"inFor", (*node).inFor}, {"closure", (*node).closure}, {"closureStar", (*node).closureStar},
		{"deferred", (*node).deferred}, {"order", (*node).order}, {"addrReceiver", (*node).addrReceiver},
	}
	for _, m := range methods {
		try(m.name, func() { m.f(nil) })
		try(m.name+" ok", func() { m.f(&node{v: 1, w: 2}) })
	}
	try("direct star", func() { gnil.star() })
	try("direct field", func() { gnil.field() })
	try("direct local", func() { var n *node; n.localStar() })
	try("stored", func() { gnil.stored() })
	try("set", func() { gnil.set(3) })
	try("repoint", func() { gnil.repoint(&node{}) })
	try("repoint nil", func() { (&node{}).repoint(nil) })

	try("param", func() { param(nil) })
	try("paramStar", func() { paramStar(nil) })
	try("paramTwo", func() { paramTwo(&node{}, nil) })
	try("paramInt", func() { paramInt(nil) })
	try("paramSlice", func() { paramSlice(nil) })
	try("paramString", func() { paramString(nil) })
	try("paramPointer", func() { paramPointer(nil) })
	try("paramPointer2", func() { paramPointer2(nil) })
	try("paramPointer2 held", func() { var p *node; paramPointer2(&p) })
	try("paramFunc", func() { paramFunc(nil) })
	try("paramAny", func() { paramAny(nil) })
	try("paramError", func() { paramError(nil) })
	try("paramMap", func() { paramMap(nil) })
	try("paramChan", func() { paramChan(nil) })
	try("paramArray", func() { paramArray(nil) })
	try("paramNamed", func() { paramNamed(nil) })
	try("paramNamedStar", func() { paramNamedStar(nil) })
	try("paramKeyword", func() { paramKeyword(nil) })
	try("paramShadow", func() { paramShadow(nil) })
	try("paramShadow ok", func() { paramShadow(&node{}) })
	try("paramGeneric", func() { paramGeneric[int](nil) })
	try("paramGeneric node", func() { paramGeneric[node](nil) })
	try("paramPointerCore", func() { paramPointerCore[*node](nil) })
	try("variadic", func() { variadic(nil, nil) })
	try("result", func() { result() })
	try("literal", func() { func(p *node) { _ = p.v; steps++ }(nil) })
	try("literalStar", func() { f := func(p *node) { _ = *p; steps++ }; f(nil) })
	try("global", func() { _ = gnil.v; steps++ })
	try("globalStar", func() { _ = *gnil; steps++ })
	try("held zero", func() { i, s, a := 0, []int(nil), any(nil); paramInt(&i); paramSlice(&s); paramAny(&a) })

	h, r := holder{p: nil}, PT(nil)
	var z *node = nil
	for _, a := range []struct {
		name string
		f    func(*node)
	}{
		{"addrField", addrField}, {"addrBlank", addrBlank}, {"addrNested", addrNested}, {"addrInner", addrInner},
		{"addrArray", addrArray}, {"addrElement", addrElement}, {"addrMethod", addrMethod}, {"addrPassed", addrPassed},
		{"addrReturned", func(p *node) { addrReturned(p); steps++ }}, {"addrGeneric", func(p *node) { addrGeneric(p) }},
	} {
		try(a.name+" word", func() { a.f(nil) })
		try(a.name+" conversion", func() { a.f((*node)(nil)) })
		try(a.name+" field", func() { a.f(h.p) })
		try(a.name+" named", func() { a.f(r) })
		try(a.name+" zero", func() { a.f(z) })
		try(a.name+" ok", func() { a.f(&node{}) })
	}
	try("address local word", func() { p := (*node)(nil); x := &p.w; _ = x; steps++ })
	addresses(nil)
	try("address of holder", func() { x := &h.p.w; _ = x; steps++ })
	try("address in literal", func() { x := &holder{}.p.w; _ = x; steps++ })
	methodValues()
	literals()
	hot()
}
