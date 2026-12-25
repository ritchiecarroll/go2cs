// An unexported method of another package, promoted: from an embedded interface, from a struct that declares it, from a
// marker; a method of the same name in this package; nil holders; generic holders.
package main

import (
	"fmt"

	"pp1/lib"
)

type beside struct{ n int }

func (beside) Beside() string { return "beside" }

type LockerAlias = lib.Locker

type (
	// markers: the method is a struct's own, and empty or not
	marked  struct{ lib.Mark }
	markedN struct {
		lib.Mark
		n int
	}
	markedTwo struct {
		lib.Mark
		beside
	}
	markedP  struct{ *lib.Mark }
	counted  struct{ lib.CountingMark }
	countedP struct{ *lib.CountingMark }
	countedB struct {
		lib.CountingMark
		beside
	}
	pmarked   struct{ *lib.PMark }
	pmarkedV  struct{ lib.PMark }
	pcounted  struct{ *lib.PCountingMark }
	pcountedV struct{ lib.PCountingMark }
	tagged    struct{ lib.TagMark }
	taggedB   struct {
		lib.TagMark
		beside
	}
	sealedByIface struct{ lib.Sealed }
	sealedTwo     struct {
		lib.Sealed
		beside
	}
	overMarked struct{ marked }
	namedMark  lib.Mark

	// a struct's own method over the embedded interface's
	overQuiet  struct{ lib.Quiet }
	overQuietP struct{ *lib.Quiet }
	overQuietB struct {
		lib.Quiet
		beside
	}
	overQN  struct{ lib.QuietNamed }
	overQNB struct {
		lib.QuietNamed
		beside
	}
	overLoud  struct{ lib.Loud }
	overLoudB struct {
		lib.Loud
		beside
	}

	// this package's method of the same name is another method
	ownSeal struct{ lib.HoldsSealer }
	ownLock struct {
		lib.HoldsLocker
		lib.HoldsTitler
	}
	ownSealOnly struct{ n int }

	// the embedded interface's method
	apart struct {
		lib.HoldsLocker
		lib.HoldsTitler
	}
	apartPointers struct {
		*lib.HoldsLocker
		*lib.HoldsTitler
	}
	viaGate  struct{ lib.HoldsGate }
	viaGateP struct{ *lib.HoldsGate }
	direct   struct {
		lib.Locker
		lib.Titler
	}
	shallow struct {
		lib.Locker
		deeper
		lib.HoldsTitler
	}
	deeper     struct{ lib.HoldsLocker }
	twoLockers struct {
		lib.HoldsLocker
		lib.OtherLocker
		lib.HoldsTitler
	}
	aliasEmbed struct {
		LockerAlias
		lib.HoldsTitler
	}
	three struct{ *mid }
	mid   struct{ low }
	low   struct {
		lib.Locker
		lib.Titler
	}
	named     apart
	overNamed struct{ named }
	sealer    struct{ lib.HoldsSealer }
	sealerB   struct {
		lib.HoldsSealer
		beside
	}

	// generic holders
	gen[T any] struct {
		lib.HoldsLocker
		lib.HoldsTitler
		v T
	}
	genOf[T any] struct {
		lib.HolderOf[T]
		lib.HoldsTitler
	}
	genMark[T any] struct {
		lib.Mark
		v T
	}
	genSealed[T any] struct {
		lib.Sealed
		v T
	}
	genSealer[T any] struct {
		lib.HoldsSealer
		v T
	}
)

func (ownSeal) seal()            { fmt.Print("[this package's seal] ") }
func (ownLock) lock() string     { return "this package's lock" }
func (ownSealOnly) seal()        {}
func (ownSealOnly) lock() string { return "mine" }

func both(label string, v, p any) {
	fmt.Println(label+":", lib.Ask(v), "|", lib.Ask(p))
}

func main() {
	d, o := lib.Door{N: "d"}, lib.Door{N: "o"}
	pd := &lib.PDoor{N: "p"}
	hl, ht := lib.HoldsLocker{Locker: o}, lib.HoldsTitler{Titler: d}

	m1, m2, m3, m4 := marked{}, markedN{n: 1}, markedTwo{}, markedP{&lib.Mark{}}
	both("01 marked", m1, &m1)
	both("02 markedN", m2, &m2)
	both("03 markedTwo", m3, &m3)
	both("04 markedP", m4, &m4)
	c1, c2, c3 := counted{}, countedP{&lib.CountingMark{}}, countedB{}
	both("05 counted", c1, &c1)
	both("06 countedP", c2, &c2)
	both("07 countedB", c3, &c3)
	p1, p2, p3, p4 := pmarked{&lib.PMark{}}, pmarkedV{}, pcounted{&lib.PCountingMark{}}, pcountedV{}
	both("08 pmarked", p1, &p1)
	both("09 pmarkedV", p2, &p2)
	both("10 pcounted", p3, &p3)
	both("11 pcountedV", p4, &p4)
	fmt.Println("12 the counts:", p3.N, p4.N)
	t1, t2 := tagged{lib.TagMark{T: 7}}, taggedB{lib.TagMark{T: 8}, beside{}}
	both("13 tagged", t1, &t1)
	both("14 taggedB", t2, &t2)
	s1, s2 := sealedByIface{lib.CountingMark{}}, sealedTwo{lib.CountingMark{}, beside{}}
	both("15 sealedByIface", s1, &s1)
	both("16 sealedTwo", s2, &s2)
	s3, s4 := sealedByIface{}, sealedTwo{}
	both("17 sealedByIface, nil", s3, &s3)
	both("18 sealedTwo, nil", s4, &s4)
	om, nm := overMarked{}, namedMark{}
	both("19 overMarked", om, &om)
	both("20 namedMark", nm, &nm)

	q1, q2, q3 := overQuiet{lib.Quiet{Sealer: d}}, overQuietP{&lib.Quiet{Sealer: d}}, overQuietB{lib.Quiet{Sealer: d}, beside{}}
	both("21 overQuiet", q1, &q1)
	both("22 overQuietP", q2, &q2)
	both("23 overQuietB", q3, &q3)
	q4, q5 := overQN{lib.QuietNamed{Sealer: d}}, overQNB{lib.QuietNamed{Sealer: d}, beside{}}
	both("24 overQN", q4, &q4)
	both("25 overQNB", q5, &q5)
	l1, l2 := overLoud{lib.Loud{Sealer: d}}, overLoudB{lib.Loud{Sealer: d}, beside{}}
	both("26 overLoud", l1, &l1)
	both("27 overLoudB", l2, &l2)
	q6, q7 := overQuiet{}, overQN{}
	both("28 overQuiet, nil", q6, &q6)
	both("29 overQN, nil", q7, &q7)

	os, ol, oo := ownSeal{lib.HoldsSealer{Sealer: d}}, ownLock{hl, ht}, ownSealOnly{}
	both("30 ownSeal", os, &os)
	os.seal()
	fmt.Println("31 ownSeal's own:", lib.Seal(os), lib.Flush())
	both("32 ownLock", ol, &ol)
	fmt.Println("33 ownLock's own:", ol.lock(), "|", lib.Use(ol), "|", lib.Lock(&ol))
	both("34 ownSealOnly", oo, &oo)

	a, ap := apart{hl, ht}, apartPointers{&hl, &ht}
	both("35 apart", a, &a)
	both("36 apartPointers", ap, &ap)
	vg, vp := viaGate{lib.HoldsGate{Gate: d}}, viaGateP{&lib.HoldsGate{Gate: d}}
	both("37 viaGate", vg, &vg)
	both("38 viaGateP", vp, &vp)
	di := direct{o, d}
	both("39 direct", di, &di)
	sh := shallow{d, deeper{hl}, ht}
	both("40 shallow", sh, &sh)
	tw := twoLockers{hl, lib.OtherLocker{Locker: d}, ht}
	both("41 twoLockers", tw, &tw)
	al := aliasEmbed{o, ht}
	both("42 aliasEmbed", al, &al)
	th := three{&mid{low{o, d}}}
	both("43 three", th, &th)
	na := named{hl, ht}
	on := overNamed{na}
	both("44 named", na, &na)
	both("45 overNamed", on, &on)
	se, sb := sealer{lib.HoldsSealer{Sealer: o}}, sealerB{lib.HoldsSealer{Sealer: o}, beside{}}
	both("46 sealer", se, &se)
	both("47 sealerB", sb, &sb)

	// one object behind the holders: the counts say which object the calls reached
	ac := apart{lib.HoldsLocker{Locker: pd}, lib.HoldsTitler{Titler: pd}}
	fmt.Println("48 a pointer behind:", lib.Use(ac), "|", lib.Use(&ac), "|", lib.Lock(ac), "|", lib.Seal(sealer{lib.HoldsSealer{Sealer: pd}}), "|", pd.Count)
	copyOf := ac
	fmt.Println("49 a copy of the holder:", lib.Use(copyOf), "|", pd.Count, "|", lib.Use(apart{lib.HoldsLocker{Locker: a}, lib.HoldsTitler{Titler: a}}))

	// nil holders: Go panics in the call
	var za apart
	var zp apartPointers
	var zt three
	both("50 apart, nil interfaces", za, &za)
	both("51 apartPointers, nil pointers", zp, &zp)
	both("52 three, a nil pointer", zt, &zt)
	half := apart{hl, lib.HoldsTitler{}}
	both("53 apart, half nil", half, &half)
	fmt.Println("54 static calls on nil:", lib.Use(za), "|", lib.Lock(&za), "|", lib.Seal(sealer{}), "|", lib.IsSealed(sealedByIface{}))

	g1, g2 := gen[int]{hl, ht, 1}, gen[string]{hl, ht, "s"}
	both("55 gen[int]", g1, &g1)
	both("56 gen[string]", g2, &g2)
	g3 := genOf[int]{lib.HolderOf[int]{Locker: o, V: 3}, ht}
	both("57 genOf[int]", g3, &g3)
	g4, g5 := genMark[int]{}, genSealed[int]{lib.CountingMark{}, 1}
	both("58 genMark[int]", g4, &g4)
	both("59 genSealed[int]", g5, &g5)
	g6 := genSealer[[]int]{lib.HoldsSealer{Sealer: o}, nil}
	both("60 genSealer[[]int]", g6, &g6)
	fmt.Println("61 static:", lib.Use(g1), "|", lib.Use(&g2), "|", lib.Lock(g3), "|", lib.IsSealed(g4), "|", lib.IsSealed(&g5), "|", lib.Seal(g6), "|", lib.Tag(t1), lib.Tag(&t2))

	// in a slice of the interface, as a map value, through any
	gates := []lib.Gate{a, &a, ap, vg, &vp, di, sh, al, th, &th, na, on, g1, ol}
	out := ""
	for _, g := range gates {
		out += lib.Use(g) + "; "
	}
	fmt.Println("62 a slice of gates:", out)
	sealers := map[string]lib.Sealer{"quiet": q1, "qn": q4, "loud": l1, "own": os, "sealer": se, "gen": g6}
	out = ""
	for _, k := range []string{"quiet", "qn", "loud", "own", "sealer", "gen"} {
		out += k + "=" + lib.Seal(sealers[k]) + "; "
	}
	fmt.Println("63 a map of sealers:", out)
	fmt.Println("64 equal holders:", a == apart{hl, ht}, any(a) == any(apart{hl, ht}), lib.Gate(a) == lib.Gate(apart{hl, ht}), m1 == marked{}, lib.Sealed(m1) == lib.Sealed(marked{}))
}
