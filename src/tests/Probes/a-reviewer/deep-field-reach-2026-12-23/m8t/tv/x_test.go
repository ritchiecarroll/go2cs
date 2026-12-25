package tv_test

import (
	"testing"

	"m8t/lib"
	"m8t/tv"
)

type ext struct{ lib.Box }
type extB struct{ lib.B }
type extK struct{ tv.Kept }
type extBn struct{ *lib.Bn }

func TestExt(t *testing.T) {
	var n lib.Namer = ext{lib.NewBox("x")}
	if n.Name() != "N:x" {
		t.Errorf("ext: %s", n.Name())
	}
	var e error = extB{lib.NewB("b")}
	if e.Error() != "E:b" {
		t.Errorf("extB: %s", e.Error())
	}
	k := extK{tv.NewKept("k")}
	n = k
	if n.Name() != "N:k" || k.Name() != "N:k" {
		t.Errorf("extK: %s", n.Name())
	}
	bn := lib.NewBn("n")
	n = extBn{&bn}
	if n.Name() != "N:n" {
		t.Errorf("extBn: %s", n.Name())
	}
}
