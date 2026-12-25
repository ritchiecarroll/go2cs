package main

import (
	"fmt"
	"t2/lib"
	"t2/lib2"
)

func show(n string, d lib2.Decoder) { fmt.Println(n, d.Decode()) }

type M struct{ lib.T }
type MP struct{ *lib.TM }

func main() {
	var d lib2.Decoder = &lib.T{}
	fmt.Println(d.Decode())
	show("T", lib.T{})
	show("&T", &lib.T{})
	show("TR", &lib.TR{})
	show("TP", &lib.TP{U: &lib2.U{}})
	show("TPI", &lib.TPI{Inner: &lib2.Inner{}})
	show("TPP", &lib.TPP{Inner: &lib2.Inner{}, U: &lib2.U{}})
	show("TM", &lib.TM{})
	show("TMP", &lib.TMP{P: &lib2.P{}})
	show("TI", &lib.TI{Decoder: lib2.U{}})
	show("TB", &lib.TB{})
	show("TBI", &lib.TBI{})
	show("TO", &lib.TO{})
	show("TPO", lib.NewTPO())
	show("TMine", &lib.TMine{})
	show("TMinePtr", lib.NewTMinePtr())
	show("TPMine", &lib.TPMine{})
	show("TOne", &lib.TOne{})
	show("TOneP", &lib.TOneP{Inner: &lib2.Inner{}})
	show("TPIn", &lib.TPIn{})
	show("TH", &lib.TH{})
	show("Far", &lib.Far{})
	show("M", &M{})
	show("MP", &MP{TM: &lib.TM{}})
}
