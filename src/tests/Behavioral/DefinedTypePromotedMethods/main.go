// DefinedTypePromotedMethods guards the methods a defined type over a struct takes from that struct's embedded fields when
// the embed is unexported and declared in another package (go-sql-driver/mysql's `type TB testing.B; tb.Fatal(err)`):
// the call, the method value, the deferred call, the method expression, the interface conversion and the method set read
// at run time.
package main

import (
	"fmt"

	"go/dtpmlib"
)

// Local is declared in this package over a struct of another, as mysql's TB is over testing.B.
type Local dtpmlib.Outer

type bumper interface {
	Bump(string)
	Count() int
}

type owner interface{ Own() string }

// Structs of this package over the other's that embed an interface this package cannot name, and defined types over
// them: the entry walks to the struct of the other package, which has the member.
type holder struct{ dtpmlib.Holder }

type DHolder holder

type pointerHolder struct {
	*dtpmlib.Holder
	n int
}

type DPointerHolder pointerHolder

type failure struct{ dtpmlib.Failure }

type DFailure failure

type wrapped struct{ dtpmlib.Wrapped }

type DWrapped wrapped

type shown struct{ dtpmlib.Shown }

type DShown shown

type twice struct{ holder }

type DTwice twice

type DDirect dtpmlib.Holder

// The struct of the other package embeds a generic type itself, and has no member of its own for a method that comes
// through it: the declaration alone has to build. One level further down it has one.
type DOverCell dtpmlib.OverCell

type DOverHidden dtpmlib.OverHidden

type DOverPointer dtpmlib.OverPointer

type DOverDeep dtpmlib.OverDeep
type DOverGetter dtpmlib.OverGetter

func genericEmbeds() {
	var a DOverCell
	var b DOverHidden
	var c DOverPointer
	var d DOverDeep
	d.Bump("x")
	fmt.Printf("%T %T %T %T %s\n", a, b, c, d, d.Own())

	e := DOverGetter(dtpmlib.NewOverGetter())
	get := DOverGetter.Get
	fmt.Println(e.Get(), get(e))
}

type hider interface{ Hid() string }

func hiddenInterfaces() {
	h := dtpmlib.NewHolder("h")
	a, b, c := DHolder{h}, DPointerHolder{&h, 1}, DFailure{dtpmlib.NewFailure("failed")}
	d, e := DWrapped{dtpmlib.NewWrapped("w")}, DShown{dtpmlib.NewShown("s")}
	f, g := DTwice{holder{h}}, DDirect(h)
	fmt.Println(a.Hid(), b.Hid(), b.n, c.Error(), d.Hid(), e.Label(), f.Hid(), g.Hid())

	var err error = c
	for _, v := range []any{a, b, d, f, g, &a} {
		found, ok := v.(hider)
		fmt.Print(ok, " ", found.Hid(), ", ")
	}
	fmt.Println(err)

	value, expression := a.Hid, DTwice.Hid
	fmt.Println(value(), expression(f))
}

func main() {
	// A defined type of the other package, reached from this one.
	var d dtpmlib.D
	d.Tag = "t"
	d.Bump("d")
	d.BumpTwice("twice")
	fmt.Println(d.Count(), d.Name(), d.Tag)

	p := &d
	p.Bump("ptr")
	fmt.Println(p.Count(), d.Count())

	// A defined type of this package.
	var l Local
	l.Bump("local")
	fmt.Println(l.Count(), l.Name())

	f := l.Bump
	f("value")
	fmt.Println(l.Count())

	func() {
		defer l.Bump("defer")
	}()
	fmt.Println(l.Count())

	var b bumper = &l
	b.Bump("iface")
	fmt.Println(b.Count(), l.Count())

	// Method expressions: the pointer type's pointer method, the value type's value method and the pointer type's value
	// method, on this package's defined type and on the other package's.
	bumpL := (*Local).Bump
	bumpL(&l, "expr")
	countL := Local.Count
	countPL := (*Local).Count
	fmt.Println(countL(l), countPL(&l))

	bumpD := (*dtpmlib.D).Bump
	bumpD(&d, "expr")
	countD := dtpmlib.D.Count
	countPD := (*dtpmlib.D).Count
	fmt.Println(countD(d), countPD(&d))

	// The method set at run time: the promoted methods are there, Outer's own Own is not.
	var x any = &d
	_, isBumper := x.(bumper)
	_, isOwner := x.(owner)
	fmt.Println(isBumper, isOwner)

	hiddenInterfaces()
	genericEmbeds()
	embeddedExpressions()
}
