// A struct embeds another package's struct that has an interface, beside a deeper method of the same name. An interface's method
// says no depth, and go2cs-gen refused the conversion (GO2CS0003), though the converter had written the struct's own forwarder.
package main

import (
	"fmt"

	"PromotedInterfaceDepth/lib"
	"PromotedInterfaceDepth/mid"
)

type deep0 struct{}

func (deep0) Speak() string { return "own" }

type deep1 struct{ deep0 }
type deep2 struct{ deep1 }
type deep3 struct{ deep2 }

type GA[T any] struct {
	lib.Wrap
	deep3
	t T
}
type GP[T any] struct {
	*lib.Wrap
	deep3
	t []T
}
type A struct {
	lib.Wrap
	deep3
}
type DA A
type DM mid.A
type In struct{ A }
type InP struct{ *A }
type InG struct{ GA[int] }
type InM struct{ mid.A }
type Two struct {
	lib.Hid
	deep3
	Out struct {
		lib.Wrap
		deep3
	}
}
type Beside struct {
	In
	deep0
}
type TwoForeign struct {
	lib.Wrap
	mid.B
}

func show[T lib.Speaker](x T) string { return x.Speak() }

func all[T any, P interface {
	*T
	lib.Speaker
}](v T) string {
	p := P(&v)
	var s lib.Speaker = p
	a, ok := any(v).(lib.Speaker)
	return fmt.Sprintf("%T %s %s %v %s;", v, s.Speak(), p.Speak(), ok, a.Speak())
}

func main() {
	w := lib.Wrap{Speaker: lib.Say{S: "w"}}
	h := lib.NewHid("h")
	a := A{Wrap: w}
	ga, gp, da, dm := GA[string]{Wrap: w}, GP[int]{Wrap: &w}, DA(a), DM{Wrap: w}
	in, inp, ing, inm := In{a}, InP{&a}, InG{GA[int]{Wrap: w}}, InM{mid.A{Wrap: w}}
	two, bes, tf := Two{Hid: h}, Beside{In: in}, TwoForeign{Wrap: w}
	two.Out.Wrap = w
	ma, mb := mid.A{Wrap: w}, mid.B{Hid: &h}
	for _, s := range []lib.Speaker{ga, &ga, gp, &gp, da, &da, dm, &dm, in, &in, inp, &inp, ing, &ing, inm, &inm, two, &two, bes, &bes, tf, &tf, ma, &ma, mb, &mb, two.Out, &two.Out} {
		fmt.Printf("%T %s;", s, s.Speak())
	}
	fmt.Println()
	fmt.Println(show(ga), show(&ga), show(gp), show(da), show(&dm), show(in), show(&inp), show(ing), show(&inm), show(two), show(bes), show(&tf), show(ma), show(&mb))
	fmt.Println(all(ga), all(gp), all(da), all(dm), all(in), all(inp), all(ing), all(inm), all(two), all(bes), all(tf), all(ma), all(mb))
	type local struct {
		lib.Wrap
		deep3
	}
	l := local{Wrap: w}
	var s lib.Speaker = &l
	fmt.Println(s.Speak(), show(l), show(&l), l.Speak(), ga.Speak(), tf.Speak(), bes.Speak())
	definedOver()
	declared()
}

// Where the struct declares the method itself, there is nothing to rank.
type said struct {
	lib.Hid
	deep3
}

func (s said) Speak() string { return "said " + s.Hid.Speak() }

type saidByPointer struct {
	*lib.Wrap
	deep3
}

func (s *saidByPointer) Speak() string { return "said by pointer " + s.Wrap.Speak() }

func declared() {
	a, b := said{Hid: lib.NewHid("h")}, saidByPointer{Wrap: &lib.Wrap{Speaker: lib.Say{S: "w"}}}
	var s, t lib.Speaker = a, &b
	_, ok := any(b).(lib.Speaker)
	fmt.Println(s.Speak(), t.Speak(), show(a), show(&a), show(&b), ok)
}
