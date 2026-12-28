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
