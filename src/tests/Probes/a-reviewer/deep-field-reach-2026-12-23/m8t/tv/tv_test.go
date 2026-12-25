package tv

import (
	"testing"

	"m8t/lib"
)

type inT struct{ wrap }
type inB struct{ lib.B }
type inBox struct{ lib.Box }

func TestIn(t *testing.T) {
	var n lib.Namer = inT{wrap{lib.N{S: "in"}}}
	if n.Name() != "N:in" {
		t.Errorf("inT: %s", n.Name())
	}
	var e error = inB{lib.NewB("b")}
	if e.Error() != "E:b" {
		t.Errorf("inB: %s", e.Error())
	}
	n = inBox{lib.NewBox("x")}
	if n.Name() != "N:x" {
		t.Errorf("inBox: %s", n.Name())
	}
	n = NewKept("k")
	if _, ok := any(NewKept("k")).(lib.Namer); !ok || n.Name() != "N:k" {
		t.Errorf("Kept: %v %s", ok, n.Name())
	}
}
