package main

import (
	"eg1/lib"
	"eg1/mid"
	"fmt"
)

type dec struct{}

func (dec) Decode() string { return "dec" }

type mine struct{}

func (mine) seal() string { return "mine" }

type fdec struct{ Decode int }
type fseal struct{ seal int }
type taker struct{}

func (*taker) Take(a string, b ...int) (int, error) { return 99, nil }

type sealer interface{ seal() string }

var _ = mid.Mid{}
var _ = lib.V{}

func show(name string, v any) {
	s, ok := v.(sealer)
	own := ""
	if ok {
		own = s.seal()
	}
	fmt.Println(name, "|", lib.Ask(v), "|", ok, own)
}

type t0 struct {
	dec
	lib.Counter
}

type t1[T any] struct {
	mid.Twice
	item1 T
}

type t2[T any] struct {
	*lib.Counter
	mid.Mid
	item2 T
}

type t3s struct {
	lib.V
	lib.Holder
	*lib.SealOnly
}
type t3 t3s

type t4 struct{ lib.V }

type t6 struct {
	*mid.Mid
	mid.GTwice[int]
}

type t7 struct {
	mid.Over
	t1[int]
}

func (*t7) seal() string { return "own *t7" }

type t9 struct{ t6 }

type t10[T any] struct {
	fseal
	*mid.Mid
	item10 T
}

type t11 struct {
	t9
	dec
}

func (t11) Decode() string { return "Decode t11" }

type t12 struct {
	t7
	t10[int]
}

func (*t12) seal() string { return "own *t12" }

type t13 struct{ *t10[int] }

type t14 struct {
	lib.PGen[string]
	lib.V
	lib.Sealed
}

func (*t14) seal() string { return "own *t14" }

type t16s struct {
	t10[int]
	lib.PGen[string]
	lib.Holder
}
type t16 t16s

type t17[T any] struct {
	taker
	t14
	lib.Text
	item17 T
}

type t18 struct {
	t0
	*t10[int]
	mid.Both
}

func (*t18) Decode() string { return "Decode *t18" }

type t19[T any] struct {
	t12
	t9
	item19 T
}

type t20 struct {
	t2[int]
	lib.Holder
	t0
}

type t21 struct {
	t6
	fdec
}

type t22 struct {
	lib.Gen[int]
	*lib.Counter
}

type t23[T any] struct {
	t16
	t10[int]
	item23 T
}

type t24 struct {
	*mid.Mid
	lib.V
}

type t25 struct{ t1[int] }

type t26s struct {
	fdec
	t9
}
type t26 t26s

type t27s struct {
	mid.GTwice[int]
	mid.Mid
	lib.Gen[int]
}
type t27 t27s

type t28 struct {
	*t11
	t1[int]
}

func (t28) Decode() string { return "Decode t28" }

type t29s struct {
	lib.Sealed
	*mid.Mid
}
type t29 t29s

type t31s struct {
	fseal
	*lib.V
	*t13
}
type t31 t31s

type t32[T any] struct {
	mid.Both
	t24
	item32 T
}

type t33 struct {
	t22
	lib.V
}

type t34[T any] struct {
	dec
	lib.Gen[int]
	item34 T
}

type t36 struct {
	mid.Over
	*t26
	t6
}

type t37 struct {
	*dec
	lib.Holder
}

type t39 struct {
	t7
	t27
}

func (t39) seal() string { return "own t39" }

type t40 struct {
	*t27
	dec
}

type t42 struct {
	t2[int]
	*t0
}

type t43[T any] struct {
	*t29
	item43 T
}

type t44[T any] struct {
	*lib.Text
	*lib.Counter
	item44 T
}

type t45[T any] struct {
	mid.Over
	lib.Sealed
	item45 T
}

type t46 struct {
	lib.Gen[int]
	*t23[int]
}

type t47 struct {
	lib.Gen[int]
	t23[int]
}

type t48 struct {
	mid.Twice
	t16
}

func (*t48) seal() string { return "own *t48" }

type t49 struct {
	*t40
	*t26
}

type t50 struct{ mid.Twice }

type t51 struct {
	*lib.SealOnly
	*t22
	t44[int]
}

type t52 struct {
	t40
	lib.Counter
}

type t53 struct {
	t18
	t4
}

type t54 struct{ t25 }

func (t54) Decode() string { return "Decode t54" }

type t55 struct{ lib.Gen[int] }

type t56 struct {
	*lib.Text
	t11
	lib.Gen[int]
}

type t57 struct{ *dec }

type t58 struct {
	lib.Text
	taker
}

type t59 struct {
	*dec
	mid.Over
}

func (t59) Decode() string { return "Decode t59" }

func main() {
	show("t0", t0{dec: dec{}, Counter: lib.Counter{Count: 1}})
	show("*t0", &t0{dec: dec{}, Counter: lib.Counter{Count: 1}})
	show("t1[int]", t1[int]{Twice: mid.NewTwice("n1")})
	show("*t1[int]", &t1[int]{Twice: mid.NewTwice("n2")})
	show("t2[int]", t2[int]{Counter: &lib.Counter{Count: 2}, Mid: mid.Mid{V: lib.V{Name: "n3"}}})
	show("*t2[int]", &t2[int]{Counter: &lib.Counter{Count: 2}, Mid: mid.Mid{V: lib.V{Name: "n4"}}})
	show("t3", t3{V: lib.V{Name: "n5"}, Holder: lib.NewHolder("n6"), SealOnly: &lib.SealOnly{S: "n7"}})
	show("*t3", &t3{V: lib.V{Name: "n8"}, Holder: lib.NewHolder("n9"), SealOnly: &lib.SealOnly{S: "n10"}})
	show("t4", t4{V: lib.V{Name: "n11"}})
	show("*t4", &t4{V: lib.V{Name: "n12"}})
	func() {
		type t5 struct{ lib.V }
		x := t5{V: lib.V{Name: "n13"}}
		show("t5", x)
		show("*t5", &x)
	}()
	show("t6", t6{Mid: &mid.Mid{V: lib.V{Name: "n14"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n15"}}})
	show("*t6", &t6{Mid: &mid.Mid{V: lib.V{Name: "n16"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n17"}}})
	show("t7", t7{Over: mid.Over(mid.NewTwice("n18")), t1: t1[int]{Twice: mid.NewTwice("n19")}})
	show("*t7", &t7{Over: mid.Over(mid.NewTwice("n20")), t1: t1[int]{Twice: mid.NewTwice("n21")}})
	func() {
		type t8 struct {
			*mid.Mid
			mid.Over
		}
		x := t8{Mid: &mid.Mid{V: lib.V{Name: "n22"}}, Over: mid.Over(mid.NewTwice("n23"))}
		show("t8", x)
		show("*t8", &x)
	}()
	show("t9", t9{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n24"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n25"}}}})
	show("*t9", &t9{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n26"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n27"}}}})
	show("t10[int]", t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n28"}}})
	show("*t10[int]", &t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n29"}}})
	show("t11", t11{t9: t9{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n30"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n31"}}}}, dec: dec{}})
	show("*t11", &t11{t9: t9{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n32"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n33"}}}}, dec: dec{}})
	show("t12", t12{t7: t7{Over: mid.Over(mid.NewTwice("n34")), t1: t1[int]{Twice: mid.NewTwice("n35")}}, t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n36"}}}})
	show("*t12", &t12{t7: t7{Over: mid.Over(mid.NewTwice("n37")), t1: t1[int]{Twice: mid.NewTwice("n38")}}, t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n39"}}}})
	show("t13", t13{t10: &t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n40"}}}})
	show("*t13", &t13{t10: &t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n41"}}}})
	show("t14", t14{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, V: lib.V{Name: "n42"}, Sealed: lib.V{Name: "n43"}})
	show("*t14", &t14{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, V: lib.V{Name: "n44"}, Sealed: lib.V{Name: "n45"}})
	func() {
		type t15 struct {
			t3
			mid.Over
		}
		x := t15{t3: t3{V: lib.V{Name: "n46"}, Holder: lib.NewHolder("n47"), SealOnly: &lib.SealOnly{S: "n48"}}, Over: mid.Over(mid.NewTwice("n49"))}
		show("t15", x)
		show("*t15", &x)
	}()
	show("t16", t16{t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n50"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, Holder: lib.NewHolder("n51")})
	show("*t16", &t16{t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n52"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, Holder: lib.NewHolder("n53")})
	show("t17[int]", t17[int]{taker: taker{}, t14: t14{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, V: lib.V{Name: "n54"}, Sealed: lib.V{Name: "n55"}}, Text: lib.Text{Txt: "n56"}})
	show("*t17[int]", &t17[int]{taker: taker{}, t14: t14{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, V: lib.V{Name: "n57"}, Sealed: lib.V{Name: "n58"}}, Text: lib.Text{Txt: "n59"}})
	show("t18", t18{t0: t0{dec: dec{}, Counter: lib.Counter{Count: 1}}, t10: &t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n60"}}}, Both: mid.NewBoth("n61")})
	show("*t18", &t18{t0: t0{dec: dec{}, Counter: lib.Counter{Count: 1}}, t10: &t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n62"}}}, Both: mid.NewBoth("n63")})
	show("t19[int]", t19[int]{t12: t12{t7: t7{Over: mid.Over(mid.NewTwice("n64")), t1: t1[int]{Twice: mid.NewTwice("n65")}}, t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n66"}}}}, t9: t9{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n67"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n68"}}}}})
	show("*t19[int]", &t19[int]{t12: t12{t7: t7{Over: mid.Over(mid.NewTwice("n69")), t1: t1[int]{Twice: mid.NewTwice("n70")}}, t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n71"}}}}, t9: t9{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n72"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n73"}}}}})
	show("t20", t20{t2: t2[int]{Counter: &lib.Counter{Count: 2}, Mid: mid.Mid{V: lib.V{Name: "n74"}}}, Holder: lib.NewHolder("n75"), t0: t0{dec: dec{}, Counter: lib.Counter{Count: 1}}})
	show("*t20", &t20{t2: t2[int]{Counter: &lib.Counter{Count: 2}, Mid: mid.Mid{V: lib.V{Name: "n76"}}}, Holder: lib.NewHolder("n77"), t0: t0{dec: dec{}, Counter: lib.Counter{Count: 1}}})
	show("t21", t21{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n78"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n79"}}}, fdec: fdec{}})
	show("*t21", &t21{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n80"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n81"}}}, fdec: fdec{}})
	show("t22", t22{Gen: lib.Gen[int]{V: lib.V{Name: "n82"}}, Counter: &lib.Counter{Count: 2}})
	show("*t22", &t22{Gen: lib.Gen[int]{V: lib.V{Name: "n83"}}, Counter: &lib.Counter{Count: 2}})
	show("t23[int]", t23[int]{t16: t16{t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n84"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, Holder: lib.NewHolder("n85")}, t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n86"}}}})
	show("*t23[int]", &t23[int]{t16: t16{t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n87"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, Holder: lib.NewHolder("n88")}, t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n89"}}}})
	show("t24", t24{Mid: &mid.Mid{V: lib.V{Name: "n90"}}, V: lib.V{Name: "n91"}})
	show("*t24", &t24{Mid: &mid.Mid{V: lib.V{Name: "n92"}}, V: lib.V{Name: "n93"}})
	show("t25", t25{t1: t1[int]{Twice: mid.NewTwice("n94")}})
	show("*t25", &t25{t1: t1[int]{Twice: mid.NewTwice("n95")}})
	show("t26", t26{fdec: fdec{}, t9: t9{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n96"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n97"}}}}})
	show("*t26", &t26{fdec: fdec{}, t9: t9{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n98"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n99"}}}}})
	show("t27", t27{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n100"}}, Mid: mid.Mid{V: lib.V{Name: "n101"}}, Gen: lib.Gen[int]{V: lib.V{Name: "n102"}}})
	show("*t27", &t27{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n103"}}, Mid: mid.Mid{V: lib.V{Name: "n104"}}, Gen: lib.Gen[int]{V: lib.V{Name: "n105"}}})
	show("t28", t28{t11: &t11{t9: t9{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n106"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n107"}}}}, dec: dec{}}, t1: t1[int]{Twice: mid.NewTwice("n108")}})
	show("*t28", &t28{t11: &t11{t9: t9{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n109"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n110"}}}}, dec: dec{}}, t1: t1[int]{Twice: mid.NewTwice("n111")}})
	show("t29", t29{Sealed: lib.V{Name: "n112"}, Mid: &mid.Mid{V: lib.V{Name: "n113"}}})
	show("*t29", &t29{Sealed: lib.V{Name: "n114"}, Mid: &mid.Mid{V: lib.V{Name: "n115"}}})
	func() {
		type t30 struct {
			t20
			*t29
		}
		x := t30{t20: t20{t2: t2[int]{Counter: &lib.Counter{Count: 2}, Mid: mid.Mid{V: lib.V{Name: "n116"}}}, Holder: lib.NewHolder("n117"), t0: t0{dec: dec{}, Counter: lib.Counter{Count: 1}}}, t29: &t29{Sealed: lib.V{Name: "n118"}, Mid: &mid.Mid{V: lib.V{Name: "n119"}}}}
		show("t30", x)
		show("*t30", &x)
	}()
	show("t31", t31{fseal: fseal{}, V: &lib.V{Name: "n120"}, t13: &t13{t10: &t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n121"}}}}})
	show("*t31", &t31{fseal: fseal{}, V: &lib.V{Name: "n122"}, t13: &t13{t10: &t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n123"}}}}})
	show("t32[int]", t32[int]{Both: mid.NewBoth("n124"), t24: t24{Mid: &mid.Mid{V: lib.V{Name: "n125"}}, V: lib.V{Name: "n126"}}})
	show("*t32[int]", &t32[int]{Both: mid.NewBoth("n127"), t24: t24{Mid: &mid.Mid{V: lib.V{Name: "n128"}}, V: lib.V{Name: "n129"}}})
	show("t33", t33{t22: t22{Gen: lib.Gen[int]{V: lib.V{Name: "n130"}}, Counter: &lib.Counter{Count: 2}}, V: lib.V{Name: "n131"}})
	show("*t33", &t33{t22: t22{Gen: lib.Gen[int]{V: lib.V{Name: "n132"}}, Counter: &lib.Counter{Count: 2}}, V: lib.V{Name: "n133"}})
	show("t34[int]", t34[int]{dec: dec{}, Gen: lib.Gen[int]{V: lib.V{Name: "n134"}}})
	show("*t34[int]", &t34[int]{dec: dec{}, Gen: lib.Gen[int]{V: lib.V{Name: "n135"}}})
	func() {
		type t35 struct {
			t3
			lib.PGen[string]
		}
		x := t35{t3: t3{V: lib.V{Name: "n136"}, Holder: lib.NewHolder("n137"), SealOnly: &lib.SealOnly{S: "n138"}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}}
		show("t35", x)
		show("*t35", &x)
	}()
	show("t36", t36{Over: mid.Over(mid.NewTwice("n139")), t26: &t26{fdec: fdec{}, t9: t9{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n140"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n141"}}}}}, t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n142"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n143"}}}})
	show("*t36", &t36{Over: mid.Over(mid.NewTwice("n144")), t26: &t26{fdec: fdec{}, t9: t9{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n145"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n146"}}}}}, t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n147"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n148"}}}})
	show("t37", t37{dec: &dec{}, Holder: lib.NewHolder("n149")})
	show("*t37", &t37{dec: &dec{}, Holder: lib.NewHolder("n150")})
	func() {
		type t38 struct {
			*t21
			fseal
		}
		x := t38{t21: &t21{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n151"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n152"}}}, fdec: fdec{}}, fseal: fseal{}}
		show("t38", x)
		show("*t38", &x)
	}()
	show("t39", t39{t7: t7{Over: mid.Over(mid.NewTwice("n153")), t1: t1[int]{Twice: mid.NewTwice("n154")}}, t27: t27{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n155"}}, Mid: mid.Mid{V: lib.V{Name: "n156"}}, Gen: lib.Gen[int]{V: lib.V{Name: "n157"}}}})
	show("*t39", &t39{t7: t7{Over: mid.Over(mid.NewTwice("n158")), t1: t1[int]{Twice: mid.NewTwice("n159")}}, t27: t27{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n160"}}, Mid: mid.Mid{V: lib.V{Name: "n161"}}, Gen: lib.Gen[int]{V: lib.V{Name: "n162"}}}})
	show("t40", t40{t27: &t27{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n163"}}, Mid: mid.Mid{V: lib.V{Name: "n164"}}, Gen: lib.Gen[int]{V: lib.V{Name: "n165"}}}, dec: dec{}})
	show("*t40", &t40{t27: &t27{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n166"}}, Mid: mid.Mid{V: lib.V{Name: "n167"}}, Gen: lib.Gen[int]{V: lib.V{Name: "n168"}}}, dec: dec{}})
	func() {
		type t41 struct {
			t21
			mid.Twice
		}
		x := t41{t21: t21{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n169"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n170"}}}, fdec: fdec{}}, Twice: mid.NewTwice("n171")}
		show("t41", x)
		show("*t41", &x)
	}()
	show("t42", t42{t2: t2[int]{Counter: &lib.Counter{Count: 2}, Mid: mid.Mid{V: lib.V{Name: "n172"}}}, t0: &t0{dec: dec{}, Counter: lib.Counter{Count: 1}}})
	show("*t42", &t42{t2: t2[int]{Counter: &lib.Counter{Count: 2}, Mid: mid.Mid{V: lib.V{Name: "n173"}}}, t0: &t0{dec: dec{}, Counter: lib.Counter{Count: 1}}})
	show("t43[int]", t43[int]{t29: &t29{Sealed: lib.V{Name: "n174"}, Mid: &mid.Mid{V: lib.V{Name: "n175"}}}})
	show("*t43[int]", &t43[int]{t29: &t29{Sealed: lib.V{Name: "n176"}, Mid: &mid.Mid{V: lib.V{Name: "n177"}}}})
	show("t44[int]", t44[int]{Text: &lib.Text{Txt: "n178"}, Counter: &lib.Counter{Count: 2}})
	show("*t44[int]", &t44[int]{Text: &lib.Text{Txt: "n179"}, Counter: &lib.Counter{Count: 2}})
	show("t45[int]", t45[int]{Over: mid.Over(mid.NewTwice("n180")), Sealed: lib.V{Name: "n181"}})
	show("*t45[int]", &t45[int]{Over: mid.Over(mid.NewTwice("n182")), Sealed: lib.V{Name: "n183"}})
	show("t46", t46{Gen: lib.Gen[int]{V: lib.V{Name: "n184"}}, t23: &t23[int]{t16: t16{t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n185"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, Holder: lib.NewHolder("n186")}, t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n187"}}}}})
	show("*t46", &t46{Gen: lib.Gen[int]{V: lib.V{Name: "n188"}}, t23: &t23[int]{t16: t16{t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n189"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, Holder: lib.NewHolder("n190")}, t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n191"}}}}})
	show("t47", t47{Gen: lib.Gen[int]{V: lib.V{Name: "n192"}}, t23: t23[int]{t16: t16{t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n193"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, Holder: lib.NewHolder("n194")}, t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n195"}}}}})
	show("*t47", &t47{Gen: lib.Gen[int]{V: lib.V{Name: "n196"}}, t23: t23[int]{t16: t16{t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n197"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, Holder: lib.NewHolder("n198")}, t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n199"}}}}})
	show("t48", t48{Twice: mid.NewTwice("n200"), t16: t16{t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n201"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, Holder: lib.NewHolder("n202")}})
	show("*t48", &t48{Twice: mid.NewTwice("n203"), t16: t16{t10: t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n204"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, Holder: lib.NewHolder("n205")}})
	show("t49", t49{t40: &t40{t27: &t27{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n206"}}, Mid: mid.Mid{V: lib.V{Name: "n207"}}, Gen: lib.Gen[int]{V: lib.V{Name: "n208"}}}, dec: dec{}}, t26: &t26{fdec: fdec{}, t9: t9{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n209"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n210"}}}}}})
	show("*t49", &t49{t40: &t40{t27: &t27{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n211"}}, Mid: mid.Mid{V: lib.V{Name: "n212"}}, Gen: lib.Gen[int]{V: lib.V{Name: "n213"}}}, dec: dec{}}, t26: &t26{fdec: fdec{}, t9: t9{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n214"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n215"}}}}}})
	show("t50", t50{Twice: mid.NewTwice("n216")})
	show("*t50", &t50{Twice: mid.NewTwice("n217")})
	show("t51", t51{SealOnly: &lib.SealOnly{S: "n218"}, t22: &t22{Gen: lib.Gen[int]{V: lib.V{Name: "n219"}}, Counter: &lib.Counter{Count: 2}}, t44: t44[int]{Text: &lib.Text{Txt: "n220"}, Counter: &lib.Counter{Count: 2}}})
	show("*t51", &t51{SealOnly: &lib.SealOnly{S: "n221"}, t22: &t22{Gen: lib.Gen[int]{V: lib.V{Name: "n222"}}, Counter: &lib.Counter{Count: 2}}, t44: t44[int]{Text: &lib.Text{Txt: "n223"}, Counter: &lib.Counter{Count: 2}}})
	show("t52", t52{t40: t40{t27: &t27{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n224"}}, Mid: mid.Mid{V: lib.V{Name: "n225"}}, Gen: lib.Gen[int]{V: lib.V{Name: "n226"}}}, dec: dec{}}, Counter: lib.Counter{Count: 1}})
	show("*t52", &t52{t40: t40{t27: &t27{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n227"}}, Mid: mid.Mid{V: lib.V{Name: "n228"}}, Gen: lib.Gen[int]{V: lib.V{Name: "n229"}}}, dec: dec{}}, Counter: lib.Counter{Count: 1}})
	show("t53", t53{t18: t18{t0: t0{dec: dec{}, Counter: lib.Counter{Count: 1}}, t10: &t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n230"}}}, Both: mid.NewBoth("n231")}, t4: t4{V: lib.V{Name: "n232"}}})
	show("*t53", &t53{t18: t18{t0: t0{dec: dec{}, Counter: lib.Counter{Count: 1}}, t10: &t10[int]{fseal: fseal{}, Mid: &mid.Mid{V: lib.V{Name: "n233"}}}, Both: mid.NewBoth("n234")}, t4: t4{V: lib.V{Name: "n235"}}})
	show("t54", t54{t25: t25{t1: t1[int]{Twice: mid.NewTwice("n236")}}})
	show("*t54", &t54{t25: t25{t1: t1[int]{Twice: mid.NewTwice("n237")}}})
	show("t55", t55{Gen: lib.Gen[int]{V: lib.V{Name: "n238"}}})
	show("*t55", &t55{Gen: lib.Gen[int]{V: lib.V{Name: "n239"}}})
	show("t56", t56{Text: &lib.Text{Txt: "n240"}, t11: t11{t9: t9{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n241"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n242"}}}}, dec: dec{}}, Gen: lib.Gen[int]{V: lib.V{Name: "n243"}}})
	show("*t56", &t56{Text: &lib.Text{Txt: "n244"}, t11: t11{t9: t9{t6: t6{Mid: &mid.Mid{V: lib.V{Name: "n245"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n246"}}}}, dec: dec{}}, Gen: lib.Gen[int]{V: lib.V{Name: "n247"}}})
	show("t57", t57{dec: &dec{}})
	show("*t57", &t57{dec: &dec{}})
	show("t58", t58{Text: lib.Text{Txt: "n248"}, taker: taker{}})
	show("*t58", &t58{Text: lib.Text{Txt: "n249"}, taker: taker{}})
	show("t59", t59{dec: &dec{}, Over: mid.Over(mid.NewTwice("n250"))})
	show("*t59", &t59{dec: &dec{}, Over: mid.Over(mid.NewTwice("n251"))})
}
