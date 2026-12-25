// ConstraintProxyEmbeddedInterface guards the self-referential constraint proxy's
// EMBEDDED-interface walk.
//
// A Go constraint interface may embed other interfaces:
//
//	type Constrained[T any] interface { Middle; lock() T }
//	type Middle             interface { Base;   event() int }
//	type Base               interface { checked() string }
//
// go2cs-gen mints a proxy type (`ImplжConstrained`) that satisfies such a constraint by
// wrapping the box and implementing the interface over ITSELF. It emitted one forwarder per
// DIRECTLY DECLARED member only, so every member reached through an embedded interface was
// missing and the proxy did not implement its own interface (CS0535, one per inherited
// member). net/http's whole test suite sits behind this: `clientserver_test.go` declares
// `type TBRun[T any] interface { testing.TB; Run(string, func(T)) bool }`, and the proxies for
// *testing.T and *testing.B were each missing all 18 members of the embedded testing.TB.
//
// Two levels of embedding are deliberate — Base through Middle through Constrained — so the
// walk is pinned as TRANSITIVE, not merely one-deep.
package main

import "fmt"

type Base interface {
	checked() string
}

// Middle embeds Base and adds its own member.
type Middle interface {
	Base
	event() int
}

// Constrained is the self-referential constraint: T appears in Clone's result, which is what
// forces the proxy (a bare box cannot satisfy a bound that names the type itself).
type Constrained[T any] interface {
	Middle
	lock() T
	// A member whose parameter is a DELEGATE over the SELF type — net/http's own constraint is
	// `Run(string, func(T)) bool`. The proxy declares it as `Action<ImplжConstrained>` while the box
	// extension its body forwards to declares `Action<ж<Impl>>`, and the two implicit conversions
	// that marshal a bare T argument for free cannot lift through a delegate: C# variance requires a
	// REFERENCE conversion and does not apply a user-defined one inside `Action<>`/`Func<>`. The
	// forwarder then binds nothing and reports CS1929 against the ref-receiver overload — an error
	// naming the RECEIVER when it is the argument that does not fit.
	params(label string, f func(T)) bool
	// The self type in a delegate's RESULT position — the same boundary crossed the other way, so a
	// remedy that marshalled only the inbound direction cannot pass this guard.
	sealed(gen func() T) T
}

type Impl struct {
	n string
	s int
}

func (p *Impl) checked() string { return p.n }
func (p *Impl) event() int      { return p.s }
func (p *Impl) lock() *Impl     { return &Impl{p.n, p.s + 1} }

func (p *Impl) params(label string, f func(*Impl)) bool {
	f(&Impl{p.n + "/" + label, p.s})
	return true
}

func (p *Impl) sealed(gen func() *Impl) *Impl { return gen() }

// use is instantiated at T = *Impl, which is the site that records the constraint proxy.
func use[T Constrained[T]](v T) {
	c := v.lock()
	// checked() arrives through TWO levels of embedding, event() through one, lock() directly.
	fmt.Println(c.checked(), c.event(), v.checked(), v.event())

	// The delegate-typed self boundary, both directions, called THROUGH the constraint.
	ok := v.params("leaf", func(child T) {
		fmt.Println("each", child.checked(), child.event())
	})

	picked := v.sealed(func() T { return v.lock() })

	fmt.Println(ok, picked.checked(), picked.event())
}

// second records the SAME (element, open-interface) pair at a second instantiation site, so the
// emitter's per-pair de-duplication is exercised: exactly one proxy must still be emitted. Its
// result is built inside the generic context deliberately — a T returned out to concrete code
// arrives as the proxy TYPE, whose forwarders are explicit interface implementations and so are
// not reachable by member lookup there. That is a separate surface from the embedded walk and is
// kept out of this guard on purpose.
func second[T Constrained[T]](v T) string {
	c := v.lock()
	return fmt.Sprint(c.checked(), "/", c.event(), "/", v.checked(), "/", v.event())
}

// callback exercises the T-boundary at a LAMBDA PARAMETER — the position net/http's
// `run[T TBRun[T]](t T, f func(t T, mode testMode), opts ...any)` uses everywhere. At
// T = ImplжConstrained the C# delegate would be `Action<ImplжConstrained, nint>`, and a lambda PARAMETER
// declaration must match the delegate exactly (C# applies no user-defined conversion there), so the
// natural box `ж<Impl>` would be CS1678 + CS1661. A function with its T in a func parameter therefore
// takes the shape witness: T is the box itself, and the callback's parameter is Go's. The callback BODY
// then calls constraint members on that parameter, by ordinary lookup on the pointer (the row
// NonSelfConstraintSliceArg holds the literal that is declared at a proxy).
func callback[T Constrained[T]](v T, f func(t T, mode int)) {
	f(v, 7)
	f(v.lock(), 8)
}

func main() {
	use(&Impl{"alpha", 1})
	use(&Impl{"beta", 10})

	fmt.Println(second(&Impl{"gamma", 100}))

	callback(&Impl{"delta", 1000}, func(t *Impl, mode int) {
		fmt.Println(t.checked(), t.event(), mode)
	})

	// The SHADOWED spelling, which is the one net/http actually has: its
	// `run(t, func(t *testing.T, mode testMode){…})` inner `t` shadows the outer `t` and so
	// shadow-renames to `tΔ1`. A literal's signature is generated from synthesized vars carrying
	// the RENDERED name, so a proxy map keyed by the Go name misses every renamed parameter — and
	// misses it ASYMMETRICALLY, since the body prologue keys off the same map: the first cut
	// emitted the prologue while leaving the declaration at the natural type, producing a
	// same-named local beside the parameter. Both halves must key on the rendered name.
	t := "outer"

	callback(&Impl{"epsilon", 2000}, func(t *Impl, mode int) {
		fmt.Println(t.checked(), t.event(), mode)
	})

	fmt.Println(t)
}
