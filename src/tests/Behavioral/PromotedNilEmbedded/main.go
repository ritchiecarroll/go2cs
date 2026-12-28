package main

import (
	"fmt"

	"go2cs/PromotedNilEmbedded/lib"
)

// Go passes an embedded pointer to the promoted method as it is. A nil one is no error until the method reads its receiver.

type node struct {
	name string
	kids []*node
}

func (n *node) kind() string        { return "node" }
func (n *node) sum(a ...int) int    { return len(a) }
func (n *node) pair() (int, string) { return 2, "p" }
func (n *node) nop()                {}
func (n *node) label() string       { return n.name }
func (n *node) set(s string)        { n.name = s }
func (n node) byValue() string      { return "value" }

type inner struct{ node }

type box[T any] struct{ v T }

func (b *box[T]) tag() string { return "box" }
func (b *box[T]) get() T      { return b.v }

type (
	one     struct{ *node }
	two     struct{ one }
	three   struct{ *two }
	deep    struct{ *inner }
	generic struct{ *box[int] }
	service struct {
		*lib.Logger
		id int
	}
	viaBase struct{ *lib.Base }
	viaWrap struct{ lib.Wrap }
)

type kinder interface{ kind() string }
type enabler interface{ Enabled() bool }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	try("one", func() any { return one{}.kind() })
	try("one var", func() any { var o one; return o.sum(1, 2) })
	try("one pointer", func() any { return (&one{}).sum(1) })
	try("one pair", func() any { o := &one{}; n, s := o.pair(); return fmt.Sprint(n, s) })
	try("one nop", func() any { var o one; o.nop(); return "ran" })
	try("one label", func() any { return one{}.label() })
	try("one set", func() any { var o one; o.set("x"); return "ran" })
	try("one byValue", func() any { return one{}.byValue() })
	try("one filled", func() any { o := one{&node{name: "a"}}; o.set("b"); return o.label() + o.byValue() })
	try("two", func() any { return two{}.kind() })
	try("two pointer", func() any { return (&two{}).kind() })
	try("three", func() any { return three{}.kind() })
	try("three outer", func() any { return three{&two{}}.kind() })
	try("deep", func() any { return deep{}.kind() })
	try("deep filled", func() any { return deep{&inner{}}.kind() })
	try("generic", func() any { return generic{}.tag() })
	try("generic get", func() any { return generic{}.get() })
	try("nil outer", func() any { var o *one; return o.kind() })

	try("interface", func() any { var k kinder = one{}; return k.kind() })
	try("interface pointer", func() any { var k kinder = &one{}; return k.kind() })
	try("interface two", func() any { return any(two{}).(kinder).kind() })
	try("method value", func() any { o := one{}; f := o.kind; return f() })
	try("method expr", func() any { return one.kind(one{}) })
	try("method expr pointer", func() any { return (*one).kind(&one{}) })
	try("deferred", func() any { o := one{}; defer o.nop(); return "ran" })

	try("service enabled", func() any { return service{}.Enabled() })
	try("service log", func() any { s := &service{id: 1}; return s.Log("abc", 1, 2) })
	try("service prefix", func() any { return service{}.Prefix() })
	try("service must", func() any { return service{}.MustPrefix() })
	try("service copy", func() any { return service{}.Copy() })
	try("service interface", func() any { var e enabler = &service{}; return e.Enabled() })
	try("via base", func() any { return viaBase{}.Enabled() })
	try("via wrap", func() any { return viaWrap{}.Enabled() })

	promotedMethodValues()
}

// Two pointer embeds: each method comes from the one that declares it.
type pair struct {
	*node
	*lib.Logger
}

func init() {
	try("pair kind", func() any { var p pair; return p.kind() })
	try("pair enabled", func() any { var p pair; return p.Enabled() })
	try("pair kinder", func() any { var k kinder = pair{}; return k.kind() })
	try("pair kinder pointer", func() any { var k kinder = &pair{}; return k.kind() })
	try("pair enabler", func() any { var e enabler = pair{}; return e.Enabled() })
	try("pair both", func() any {
		var b interface {
			kinder
			enabler
			MustPrefix() string
		} = pair{}
		return fmt.Sprint(b.kind(), b.Enabled(), b.MustPrefix())
	})
}

func (s *service) through() bool { return s.Enabled() }
func through(s *service) int     { return s.Log("x") }

func init() {
	try("receiver", func() any { return (&service{}).through() })
	try("parameter", func() any { return through(&service{}) })
	try("filled", func() any {
		s := &service{Logger: &lib.Logger{}}
		return s.Prefix() + s.MustPrefix() + s.Copy()
	})
}

// A method of a value embed below a nil pointer: Go takes the embed's address first, and that panics, also where the method
// never reads its receiver, returns it, or is only bound.
type leaf struct{ n int }

func (l *leaf) self() any     { return l }
func (l *leaf) isNil() bool   { return l == nil }
func (l *leaf) quiet() string { return "quiet" }
func (l leaf) value() int     { return l.n }

type branch struct {
	pad int
	leaf
}
type atStart struct{ leaf }
type tree struct {
	id int
	*branch
}
type treeAtStart struct{ *atStart }
type forest struct {
	tree
	name string
}
type grove struct{ *tree }
type plant[T any] struct {
	pad T
	leaf
}
type garden[T any] struct{ *plant[T] }
type park tree
type viaLib struct {
	id int
	*lib.Base
}

type quieter interface{ quiet() string }
type selfer interface{ self() any }

func called(l *leaf) string { return "called" }

func init() {
	var t tree
	var s treeAtStart
	var f forest
	var g garden[string]
	var p park
	var v viaLib
	gr := grove{&tree{}}
	try("tree self", func() any { return t.self() })
	try("tree isNil", func() any { return t.isNil() })
	try("tree quiet", func() any { return t.quiet() })
	try("tree value", func() any { return t.value() })
	try("tree pointer", func() any { return (&t).isNil() })
	try("tree expr", func() any { return tree.self(t) })
	try("tree pointer expr", func() any { return (*tree).isNil(&t) })
	try("tree path", func() any { return t.branch.leaf.isNil() })
	try("tree interface", func() any { var i quieter = t; return i.quiet() })
	try("tree interface pointer", func() any { var i selfer = &t; return i.self() })
	try("tree address", func() any { l := &t.branch.leaf; return l == nil })
	try("tree promoted address", func() any { l := &t.leaf; return l == nil })
	try("tree field address", func() any { n := &t.n; return n == nil })
	try("tree argument", func() any { return called(&t.leaf) })
	try("tree value bound", func() any { q := t.quiet; return q != nil })
	try("tree deferred", func() any { defer fmt.Println("tree deferred before"); defer t.quiet(); return "reached" })
	try("tree spawned", func() any { go t.quiet(); return "reached" })
	try("start self", func() any { return s.self() })
	try("start isNil", func() any { return s.isNil() })
	try("start value bound", func() any { q := s.isNil; return q != nil })
	try("forest isNil", func() any { return f.isNil() })
	try("forest value bound", func() any { q := f.quiet; return q != nil })
	try("grove isNil", func() any { return gr.isNil() })
	try("grove deferred", func() any { defer gr.quiet(); return "reached" })
	try("grove value bound", func() any { q := gr.quiet; return q != nil })
	try("garden isNil", func() any { return g.isNil() })
	try("garden value bound", func() any { q := g.quiet; return q != nil })
	try("park self", func() any { return p.self() })
	try("park expr", func() any { return park.isNil(p) })
	try("lib enabled", func() any { return v.Enabled() })
	try("lib log", func() any { return v.Log("abc") })
	try("lib value bound", func() any { q := v.Enabled; return q != nil })

	// The same through a pointer that is set, and a method of the pointer's own type, whose nil receiver is no error.
	t.branch, s.atStart = &branch{leaf: leaf{4}}, &atStart{leaf{5}}
	try("set tree", func() any { return fmt.Sprint(t.isNil(), t.quiet(), t.value(), t.self() == any(&t.leaf)) })
	try("set start", func() any { q := s.isNil; return q() })
	try("set deferred", func() any { defer t.quiet(); return "reached" })
	try("own method bound", func() any { var o one; q := o.kind; return q() })
}
