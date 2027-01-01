// ForeignUnnamedStructInterface gives a value of another package's unnamed struct, or a pointer to one, to an interface that
// it implements through what it embeds: golang.org/x/text's cldr declares its whole document that way, and its cldrtree and
// date take the parts as an interface of their own.
//
// The C# type of such a struct is a type that lib's conversion declares, so neither package can make it implement the
// interface: go2cs-gen writes an adapter here, `lib_Doc_PartжKinder`, as for a named type of another package. The interface is
// this package's, or a third one's (fmt.Stringer, error). Every place that converts is here once.
package main

import (
	"fmt"

	"ForeignUnnamedStructInterface/lib"
)

type Kinder interface{ Kind() string }

type Renamer interface {
	Kinder
	Rename(string)
}

type Nummer interface{ Num() int }

func kind(k Kinder) string { return k.Kind() }

func kinds(ks ...Kinder) (all []string) {
	for _, k := range ks {
		all = append(all, k.Kind())
	}
	return all
}

func num(n Nummer) int { return n.Num() }

func result(d *lib.Doc) Kinder { return d.Part }

func two(d *lib.Doc) (Kinder, error) { return d.Part, d.Val }

type holder struct{ k Kinder }

func main() {
	d := lib.New()

	fmt.Println("argument", kind(d.Part), kinds(d.Part, d.List[0], d.List[0].Deep))
	var k Kinder = d.Part
	fmt.Println("variable", k.Kind())
	k = d.List[0]
	fmt.Println("assignment", k.Kind())
	fmt.Println("result", result(d).Kind())
	k, err := two(d)
	fmt.Println("results", k.Kind(), err)
	fmt.Println("elements", []Kinder{d.Part}[0].Kind(), map[string]Kinder{"a": d.Part}["a"].Kind(), holder{d.Part}.k.Kind(), holder{k: d.Part}.k.Kind())
	fmt.Println("converted", Kinder(d.Part).Kind(), Nummer(d.Val).Num())
	ch := make(chan Kinder, 1)
	ch <- d.Part
	fmt.Println("sent", (<-ch).Kind())

	// Structs four levels down.
	for _, one := range d.One {
		for _, two := range one.Two {
			for _, three := range two.Three {
				fmt.Println("levels", kind(one), kind(two), kind(three), kind(three.Four[0]))
			}
		}
	}

	// Another package's interface over another package's struct.
	var s fmt.Stringer = d.Part
	err = d.Val
	fmt.Println("third package", s, err, s.String(), err.Error())

	// The pointer is shared, the value is copied.
	var r Renamer = d.Part
	r.Rename("new")
	n := Nummer(d.Val)
	d.Val.N = 8
	fmt.Println("shared and copied", d.Part.Type, k.Kind(), n.Num(), num(d.Val))

	// Two conversions of one pointer are equal, and the original comes back out.
	fmt.Println("equal", Kinder(d.Part) == Kinder(d.Part), Kinder(d.Part) == Kinder(d.List[0]), any(k) == lib.Part(d), any(k) == any(d.Part), Nummer(d.Val) == Nummer(d.Val))
	p, ok := k.(*struct {
		lib.Common
		Year string
	})
	fmt.Println("asserted back", ok, p == d.Part)
	_, isNummer := k.(Nummer)
	_, isRenamer := k.(Renamer)
	fmt.Println("asserted on", isNummer, isRenamer)
	fmt.Printf("%T %T\n", k, n)

	// A struct written here that embeds another package's type.
	own := struct {
		lib.Value
		T int
	}{lib.Value{N: 9}, 1}
	fmt.Println("own", num(own), Nummer(own).Num(), kind(&struct {
		lib.Common
		B bool
	}{lib.Common{Type: "literal"}, true}))

	fmt.Println("own in a field", holder{&struct{ lib.Common }{lib.Common{Type: "field"}}}.k.Kind())

	// Conversions that lib makes too.
	var shown, label lib.Namer = lib.Shown, lib.Ptr
	fmt.Println("at home", shown.Name(), label.Name(), label == lib.Own, shown == lib.Namer(lib.Shown))

	// The same struct types, spelled in this package.
	fmt.Println("spelled here", lib.OverPart(func(p *struct {
		lib.Common
		Year string
	}) string {
		var r Renamer = p
		return r.Kind() + kind(p)
	}, d), lib.OverVal(func(x struct {
		lib.Value
		S string
	}) int {
		var n Nummer = x
		return n.Num() + num(x)
	}, d))
	var local struct {
		lib.Value
		S string
	} = d.Val
	var ln Nummer = local
	fmt.Println("variable of the type", ln.Num(), ln == Nummer(d.Val))

	d.Part = nil
	k = d.Part
	fmt.Println("nil pointer", k == nil, any(k) == nil)

	fields()
	hidden()
}
