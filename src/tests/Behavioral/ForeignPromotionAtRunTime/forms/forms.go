// Package forms: each form of the interface and of the type that has the method through an embed.
package forms

import (
	"fmt"

	"ForeignPromotionAtRunTime/forms/lib"
	"ForeignPromotionAtRunTime/forms/mid"
	"ForeignPromotionAtRunTime/forms/other"
)

type U struct{ lib.T }
type UP struct{ *lib.T }
type Deep struct{ U }
type ownM struct{ lib.T }

func (ownM) m() string { return "main's m" }

type mainM interface{ m() string }
type tie struct {
	lib.T
	lib.Q
}
type tieDeep struct {
	U
	lib.Q
}
type twoPkgs struct {
	lib.T
	Other
}
type Other struct{ other.T }
type libOwn struct{ lib.Own }
type hid struct{ lib.Hid }
type viaMid struct{ mid.Deep }
type viaMidPtr struct{ mid.Ptr }
type field struct{ T lib.T }
type server struct{ lib.Un }
type serverPtr struct{ *lib.Un }
type G[X any] struct {
	lib.T
	X X
}
type D lib.T
type D2 U
type sameName struct {
	A
	B
}
type A struct{ U }
type B struct{ U }

func all(n string, v any) {
	fmt.Println(n, "|", lib.Name(v), "|", lib.Ptr(v), "|", lib.Both(v), "|", lib.Gen(v), "|", lib.Lit(v), "|", lib.Switch(v), "|", lib.ExpOf(v), "|", other.Name(v))
	fmt.Println("  ", lib.Impl(v), "|", lib.Set(v), "|", lib.Must(v))
}

// Run runs it.
func Run() {
	all("T", lib.T{1})
	all("*T", &lib.T{1})
	all("U", U{lib.T{2}})
	u := &U{lib.T{2}}
	all("*U", u)
	fmt.Println(u.N)
	all("UP", UP{&lib.T{3}})
	all("*UP", &UP{&lib.T{3}})
	all("Deep", Deep{U{lib.T{4}}})
	all("*Deep", &Deep{U{lib.T{4}}})
	all("ownM", ownM{lib.T{5}})
	_, ok := any(ownM{}).(mainM)
	x, ok2 := any(U{}).(mainM)
	fmt.Println(ok, ok2, x == nil)
	all("tie", tie{lib.T{6}, lib.Q{7}})
	all("tieDeep", tieDeep{U{lib.T{6}}, lib.Q{7}})
	all("twoPkgs", twoPkgs{lib.T{8}, Other{other.T{9}}})
	all("libOwn", libOwn{lib.Own{lib.T{10}}})
	all("hid", hid{lib.NewHid(11)})
	all("*hid", &hid{lib.NewHid(11)})
	all("mid", mid.Deep{lib.T{12}})
	all("viaMid", viaMid{mid.Deep{lib.T{12}}})
	all("viaMidPtr", viaMidPtr{mid.Ptr{&lib.T{13}}})
	all("midM", mid.M{lib.NewHid(14)})
	all("field", field{lib.T{15}})
	all("anon", struct{ lib.T }{lib.T{16}})
	all("*anon", &struct{ lib.T }{lib.T{16}})
	all("anon2", struct {
		X int
		U
	}{1, U{lib.T{17}}})
	all("G", G[int]{lib.T{18}, 1})
	all("*G", &G[string]{lib.T{18}, "a"})
	all("D", D{19})
	all("D2", D2{lib.T{20}})
	all("same", sameName{A{U{lib.T{1}}}, B{U{lib.T{2}}}})
	fmt.Println(lib.Register(server{}), lib.Register(&server{}), lib.Register(serverPtr{&lib.Un{}}), lib.Register(1))
	func() {
		defer func() { fmt.Println("nil embed:", recover() != nil) }()
		fmt.Println(lib.Register(serverPtr{}))
	}()
	func() {
		defer func() { fmt.Println("nil *T:", recover() != nil) }()
		fmt.Println(lib.Name(UP{}))
	}()
}
