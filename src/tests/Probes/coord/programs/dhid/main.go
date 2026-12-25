package main

import (
	"fmt"

	"example.com/dhid/lib"
	"example.com/dhid/other"
)

type wx struct{ lib.X }

type DX wx

type wb struct{ lib.B }

type DB wb

type pwx struct{ *lib.X }

type DPX pwx

type pwb struct {
	*lib.B
	n int
}

type DPB pwb

type wd struct{ lib.Deep }

type DD wd

type wwx struct{ wx }

type DWX wwx

type D1 lib.X

type D2 lib.B

type wc struct{ lib.C }

type DC wc

type D3 lib.C

type DWC struct{ DC }

type wb2 struct{ lib.Box2 }

type DB2 wb2

type wbx struct{ lib.Box }

type DBX wbx

type DOW other.W

type DOV other.V

type D4 lib.Deep

type D5 lib.Box2

type hider interface{ Hid() string }

func main() {
	x := lib.NewX("x")
	b := lib.NewB("b")
	fmt.Println(wx{x}.X.Hid(), wb{b}.B.Error())
	fmt.Println(D1(x), len(fmt.Sprint(D2(b))) > 0)
	c := DC{lib.C{Name: "c"}}
	c.Add(2)
	fmt.Println(c.Get(), c.Own())
	d := D3{Name: "d"}
	d.Add(3)
	fmt.Println(d.Get())
	e := DWC{c}
	e.Add(5)
	fmt.Println(e.Get(), c.Get())
	_, _, _, _, _, _ = DX{x}, DB{b}, DPX{&x}, DPB{&b, 1}, DD{lib.NewDeep("d")}, DWX{wx{x}}
	_ = DOV(other.NewV("v"))
	dx, db, dpx, dpb, dd, dwx := DX{x}, DB{b}, DPX{&x}, DPB{&b, 1}, DD{lib.NewDeep("deep")}, DWX{wx{x}}
	fmt.Println(dx.Hid(), db.Error(), dpx.Hid(), dpb.Error(), dd.Hid(), dwx.Hid())
	db2, dbx, dow, d4, d5 := DB2{lib.NewBox2("two")}, DBX{lib.NewBox("box")}, DOW(other.NewW("w")), D4(lib.NewDeep("four")), D5(lib.NewBox2("five"))
	fmt.Println(db2.Hid(), dbx.Name(), dow.Hid(), d4.Hid(), d5.Hid())
	for _, v := range []any{dx, dpx, dd, dwx, db2, dow, d4, d5, &dx} {
		h, ok := v.(hider)
		if ok {
			fmt.Print(h.Hid(), " ")
		} else {
			fmt.Printf("%T no ", v)
		}
	}
	var err error = db
	_, isErr := any(&dpb).(error)
	fmt.Println(err, isErr, D1(x).Hid(), D2(b).Error())
	f, g := dx.Hid, DD.Hid
	fmt.Println(f(), g(dd))
	fmt.Println("declared")
}
