package main

import (
	"eg2/lib"
	"eg2/mid"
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

type t0 struct{ lib.Counter }

type t1 struct {
	taker
	lib.Sealed
}

type t2 struct {
	t0
	t1
	mid.GTwice[int]
}

type t3[T any] struct {
	mid.GTwice[int]
	t0
	t1
	item3 T
}

type t4[T any] struct {
	*t1
	*t2
	lib.PGen[string]
	item4 T
}

type t5 struct {
	t3[int]
	lib.PGen[string]
	fseal
}

func (*t5) seal() string { return "own *t5" }

type t7s struct {
	t5
	mid.Both
}
type t7 t7s

type t8 struct {
	fseal
	*dec
}

type t9s struct {
	t7
	t5
}
type t9 t9s

type t10 struct{ lib.Gen[int] }

func (t10) seal() string { return "own t10" }

type t11 struct {
	*lib.Counter
	*t0
}

type t12 struct{ lib.Text }

func (*t12) Decode() string { return "Decode *t12" }

type t13 struct {
	*lib.V
	t12
}

type t14 struct {
	t3[int]
	*t1
}

func (t14) seal() string { return "own t14" }

type t15 struct {
	t14
	mid.GTwice[int]
}

func (t15) seal() string { return "own t15" }

type t16s struct {
	*lib.SealOnly
	*t0
}
type t16 t16s

type t17[T any] struct {
	*t16
	item17 T
}

type t18 struct {
	taker
	t9
	fseal
}

type t19 struct {
	lib.Counter
	lib.Gen[int]
}

func (t19) Decode() string { return "Decode t19" }

type t20 struct{ t4[int] }

func (*t20) seal() string { return "own *t20" }

type t21 struct {
	lib.Text
	lib.Gen[int]
}

type t22[T any] struct {
	*mid.Mid
	fseal
	item22 T
}

type t23[T any] struct {
	lib.Holder
	*t5
	item23 T
}

type t24 struct {
	fseal
	*lib.SealOnly
}

type t25 struct {
	t2
	*dec
}

func (*t25) seal() string { return "own *t25" }

type t26 struct {
	lib.Holder
	lib.V
}

type t27 struct{ *t5 }

func (t27) seal() string { return "own t27" }

type t28s struct {
	*t0
	*t7
}
type t28 t28s

type t29s struct {
	mid.Over
	lib.SealOnly
}
type t29 t29s

type t30 struct {
	*mid.Mid
	t0
}

type t31[T any] struct {
	dec
	t3[int]
	item31 T
}

type t32 struct {
	t31[int]
	lib.Sealed
}

func (*t32) seal() string { return "own *t32" }

type t33 struct {
	*t27
	t1
}

type t34 struct {
	mid.Twice
	*t4[int]
}

type t35s struct {
	*t4[int]
	*lib.Counter
}
type t35 t35s

type t36 struct {
	*t30
	*t8
}

type t37s struct{ lib.Gen[int] }
type t37 t37s

type t38 struct {
	fseal
	t31[int]
}

func (*t38) seal() string { return "own *t38" }

type t39[T any] struct {
	*t30
	t31[int]
	item39 T
}

type t40s struct {
	fdec
	*t15
}
type t40 t40s

type t41s struct {
	fseal
	lib.Counter
}
type t41 t41s

type t43 struct{ t19 }

func (*t43) seal() string { return "own *t43" }

type t44 struct {
	*t19
	*mid.Mid
}

type t46s struct {
	fseal
	t23[int]
}
type t46 t46s

type t47 struct {
	taker
	t39[int]
}

func (t47) seal() string { return "own t47" }

type t49 struct {
	mid.Both
	t36
}

func (t49) seal() string { return "own t49" }

type t52s struct {
	*lib.Counter
	t14
}
type t52 t52s

type t53 struct {
	*lib.Counter
	t36
}

type t54 struct {
	dec
	mid.Both
}

func (t54) seal() string { return "own t54" }

type t55[T any] struct {
	*mid.Mid
	item55 T
}

type t56 struct {
	*lib.Text
	lib.SealOnly
}

func (t56) seal() string { return "own t56" }

type t57 struct {
	t32
	lib.Counter
}

func (*t57) seal() string { return "own *t57" }

type t58s struct {
	mid.GTwice[int]
	lib.Counter
}
type t58 t58s

type t59s struct {
	t54
	lib.Holder
}
type t59 t59s

func main() {
	show("t0", t0{Counter: lib.Counter{Count: 1}})
	show("*t0", &t0{Counter: lib.Counter{Count: 1}})
	show("t1", t1{taker: taker{}, Sealed: lib.V{Name: "n1"}})
	show("*t1", &t1{taker: taker{}, Sealed: lib.V{Name: "n2"}})
	show("t2", t2{t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n3"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n4"}}})
	show("*t2", &t2{t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n5"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n6"}}})
	show("t3[int]", t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n7"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n8"}}})
	show("*t3[int]", &t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n9"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n10"}}})
	show("t4[int]", t4[int]{t1: &t1{taker: taker{}, Sealed: lib.V{Name: "n11"}}, t2: &t2{t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n12"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n13"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}})
	show("*t4[int]", &t4[int]{t1: &t1{taker: taker{}, Sealed: lib.V{Name: "n14"}}, t2: &t2{t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n15"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n16"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}})
	show("t5", t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n17"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n18"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}})
	show("*t5", &t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n19"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n20"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}})
	func() {
		type t6 struct {
			t2
			lib.PGen[string]
			mid.Twice
		}
		x := t6{t2: t2{t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n21"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n22"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, Twice: mid.NewTwice("n23")}
		show("t6", x)
		show("*t6", &x)
	}()
	show("t7", t7{t5: t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n24"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n25"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}, Both: mid.NewBoth("n26")})
	show("*t7", &t7{t5: t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n27"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n28"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}, Both: mid.NewBoth("n29")})
	show("t8", t8{fseal: fseal{}, dec: &dec{}})
	show("*t8", &t8{fseal: fseal{}, dec: &dec{}})
	show("t9", t9{t7: t7{t5: t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n30"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n31"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}, Both: mid.NewBoth("n32")}, t5: t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n33"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n34"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}})
	show("*t9", &t9{t7: t7{t5: t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n35"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n36"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}, Both: mid.NewBoth("n37")}, t5: t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n38"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n39"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}})
	show("t10", t10{Gen: lib.Gen[int]{V: lib.V{Name: "n40"}}})
	show("*t10", &t10{Gen: lib.Gen[int]{V: lib.V{Name: "n41"}}})
	show("t11", t11{Counter: &lib.Counter{Count: 2}, t0: &t0{Counter: lib.Counter{Count: 1}}})
	show("*t11", &t11{Counter: &lib.Counter{Count: 2}, t0: &t0{Counter: lib.Counter{Count: 1}}})
	show("t12", t12{Text: lib.Text{Txt: "n42"}})
	show("*t12", &t12{Text: lib.Text{Txt: "n43"}})
	show("t13", t13{V: &lib.V{Name: "n44"}, t12: t12{Text: lib.Text{Txt: "n45"}}})
	show("*t13", &t13{V: &lib.V{Name: "n46"}, t12: t12{Text: lib.Text{Txt: "n47"}}})
	show("t14", t14{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n48"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n49"}}}, t1: &t1{taker: taker{}, Sealed: lib.V{Name: "n50"}}})
	show("*t14", &t14{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n51"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n52"}}}, t1: &t1{taker: taker{}, Sealed: lib.V{Name: "n53"}}})
	show("t15", t15{t14: t14{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n54"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n55"}}}, t1: &t1{taker: taker{}, Sealed: lib.V{Name: "n56"}}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n57"}}})
	show("*t15", &t15{t14: t14{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n58"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n59"}}}, t1: &t1{taker: taker{}, Sealed: lib.V{Name: "n60"}}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n61"}}})
	show("t16", t16{SealOnly: &lib.SealOnly{S: "n62"}, t0: &t0{Counter: lib.Counter{Count: 1}}})
	show("*t16", &t16{SealOnly: &lib.SealOnly{S: "n63"}, t0: &t0{Counter: lib.Counter{Count: 1}}})
	show("t17[int]", t17[int]{t16: &t16{SealOnly: &lib.SealOnly{S: "n64"}, t0: &t0{Counter: lib.Counter{Count: 1}}}})
	show("*t17[int]", &t17[int]{t16: &t16{SealOnly: &lib.SealOnly{S: "n65"}, t0: &t0{Counter: lib.Counter{Count: 1}}}})
	show("t18", t18{taker: taker{}, t9: t9{t7: t7{t5: t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n66"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n67"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}, Both: mid.NewBoth("n68")}, t5: t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n69"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n70"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}}, fseal: fseal{}})
	show("*t18", &t18{taker: taker{}, t9: t9{t7: t7{t5: t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n71"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n72"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}, Both: mid.NewBoth("n73")}, t5: t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n74"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n75"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}}, fseal: fseal{}})
	show("t19", t19{Counter: lib.Counter{Count: 1}, Gen: lib.Gen[int]{V: lib.V{Name: "n76"}}})
	show("*t19", &t19{Counter: lib.Counter{Count: 1}, Gen: lib.Gen[int]{V: lib.V{Name: "n77"}}})
	show("t20", t20{t4: t4[int]{t1: &t1{taker: taker{}, Sealed: lib.V{Name: "n78"}}, t2: &t2{t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n79"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n80"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}}})
	show("*t20", &t20{t4: t4[int]{t1: &t1{taker: taker{}, Sealed: lib.V{Name: "n81"}}, t2: &t2{t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n82"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n83"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}}})
	show("t21", t21{Text: lib.Text{Txt: "n84"}, Gen: lib.Gen[int]{V: lib.V{Name: "n85"}}})
	show("*t21", &t21{Text: lib.Text{Txt: "n86"}, Gen: lib.Gen[int]{V: lib.V{Name: "n87"}}})
	show("t22[int]", t22[int]{Mid: &mid.Mid{V: lib.V{Name: "n88"}}, fseal: fseal{}})
	show("*t22[int]", &t22[int]{Mid: &mid.Mid{V: lib.V{Name: "n89"}}, fseal: fseal{}})
	show("t23[int]", t23[int]{Holder: lib.NewHolder("n90"), t5: &t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n91"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n92"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}})
	show("*t23[int]", &t23[int]{Holder: lib.NewHolder("n93"), t5: &t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n94"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n95"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}})
	show("t24", t24{fseal: fseal{}, SealOnly: &lib.SealOnly{S: "n96"}})
	show("*t24", &t24{fseal: fseal{}, SealOnly: &lib.SealOnly{S: "n97"}})
	show("t25", t25{t2: t2{t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n98"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n99"}}}, dec: &dec{}})
	show("*t25", &t25{t2: t2{t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n100"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n101"}}}, dec: &dec{}})
	show("t26", t26{Holder: lib.NewHolder("n102"), V: lib.V{Name: "n103"}})
	show("*t26", &t26{Holder: lib.NewHolder("n104"), V: lib.V{Name: "n105"}})
	show("t27", t27{t5: &t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n106"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n107"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}})
	show("*t27", &t27{t5: &t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n108"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n109"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}})
	show("t28", t28{t0: &t0{Counter: lib.Counter{Count: 1}}, t7: &t7{t5: t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n110"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n111"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}, Both: mid.NewBoth("n112")}})
	show("*t28", &t28{t0: &t0{Counter: lib.Counter{Count: 1}}, t7: &t7{t5: t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n113"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n114"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}, Both: mid.NewBoth("n115")}})
	show("t29", t29{Over: mid.Over(mid.NewTwice("n116")), SealOnly: lib.SealOnly{S: "n117"}})
	show("*t29", &t29{Over: mid.Over(mid.NewTwice("n118")), SealOnly: lib.SealOnly{S: "n119"}})
	show("t30", t30{Mid: &mid.Mid{V: lib.V{Name: "n120"}}, t0: t0{Counter: lib.Counter{Count: 1}}})
	show("*t30", &t30{Mid: &mid.Mid{V: lib.V{Name: "n121"}}, t0: t0{Counter: lib.Counter{Count: 1}}})
	show("t31[int]", t31[int]{dec: dec{}, t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n122"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n123"}}}})
	show("*t31[int]", &t31[int]{dec: dec{}, t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n124"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n125"}}}})
	show("t32", t32{t31: t31[int]{dec: dec{}, t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n126"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n127"}}}}, Sealed: lib.V{Name: "n128"}})
	show("*t32", &t32{t31: t31[int]{dec: dec{}, t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n129"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n130"}}}}, Sealed: lib.V{Name: "n131"}})
	show("t33", t33{t27: &t27{t5: &t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n132"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n133"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n134"}}})
	show("*t33", &t33{t27: &t27{t5: &t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n135"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n136"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n137"}}})
	show("t34", t34{Twice: mid.NewTwice("n138"), t4: &t4[int]{t1: &t1{taker: taker{}, Sealed: lib.V{Name: "n139"}}, t2: &t2{t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n140"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n141"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}}})
	show("*t34", &t34{Twice: mid.NewTwice("n142"), t4: &t4[int]{t1: &t1{taker: taker{}, Sealed: lib.V{Name: "n143"}}, t2: &t2{t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n144"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n145"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}}})
	show("t35", t35{t4: &t4[int]{t1: &t1{taker: taker{}, Sealed: lib.V{Name: "n146"}}, t2: &t2{t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n147"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n148"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}}, Counter: &lib.Counter{Count: 2}})
	show("*t35", &t35{t4: &t4[int]{t1: &t1{taker: taker{}, Sealed: lib.V{Name: "n149"}}, t2: &t2{t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n150"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n151"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}}, Counter: &lib.Counter{Count: 2}})
	show("t36", t36{t30: &t30{Mid: &mid.Mid{V: lib.V{Name: "n152"}}, t0: t0{Counter: lib.Counter{Count: 1}}}, t8: &t8{fseal: fseal{}, dec: &dec{}}})
	show("*t36", &t36{t30: &t30{Mid: &mid.Mid{V: lib.V{Name: "n153"}}, t0: t0{Counter: lib.Counter{Count: 1}}}, t8: &t8{fseal: fseal{}, dec: &dec{}}})
	show("t37", t37{Gen: lib.Gen[int]{V: lib.V{Name: "n154"}}})
	show("*t37", &t37{Gen: lib.Gen[int]{V: lib.V{Name: "n155"}}})
	show("t38", t38{fseal: fseal{}, t31: t31[int]{dec: dec{}, t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n156"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n157"}}}}})
	show("*t38", &t38{fseal: fseal{}, t31: t31[int]{dec: dec{}, t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n158"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n159"}}}}})
	show("t39[int]", t39[int]{t30: &t30{Mid: &mid.Mid{V: lib.V{Name: "n160"}}, t0: t0{Counter: lib.Counter{Count: 1}}}, t31: t31[int]{dec: dec{}, t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n161"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n162"}}}}})
	show("*t39[int]", &t39[int]{t30: &t30{Mid: &mid.Mid{V: lib.V{Name: "n163"}}, t0: t0{Counter: lib.Counter{Count: 1}}}, t31: t31[int]{dec: dec{}, t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n164"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n165"}}}}})
	show("t40", t40{fdec: fdec{}, t15: &t15{t14: t14{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n166"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n167"}}}, t1: &t1{taker: taker{}, Sealed: lib.V{Name: "n168"}}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n169"}}}})
	show("*t40", &t40{fdec: fdec{}, t15: &t15{t14: t14{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n170"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n171"}}}, t1: &t1{taker: taker{}, Sealed: lib.V{Name: "n172"}}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n173"}}}})
	show("t41", t41{fseal: fseal{}, Counter: lib.Counter{Count: 1}})
	show("*t41", &t41{fseal: fseal{}, Counter: lib.Counter{Count: 1}})
	func() {
		type t42 struct {
			*t23[int]
			*mid.Mid
			lib.Counter
		}
		x := t42{t23: &t23[int]{Holder: lib.NewHolder("n174"), t5: &t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n175"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n176"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}}, Mid: &mid.Mid{V: lib.V{Name: "n177"}}, Counter: lib.Counter{Count: 1}}
		show("t42", x)
		show("*t42", &x)
	}()
	show("t43", t43{t19: t19{Counter: lib.Counter{Count: 1}, Gen: lib.Gen[int]{V: lib.V{Name: "n178"}}}})
	show("*t43", &t43{t19: t19{Counter: lib.Counter{Count: 1}, Gen: lib.Gen[int]{V: lib.V{Name: "n179"}}}})
	show("t44", t44{t19: &t19{Counter: lib.Counter{Count: 1}, Gen: lib.Gen[int]{V: lib.V{Name: "n180"}}}, Mid: &mid.Mid{V: lib.V{Name: "n181"}}})
	show("*t44", &t44{t19: &t19{Counter: lib.Counter{Count: 1}, Gen: lib.Gen[int]{V: lib.V{Name: "n182"}}}, Mid: &mid.Mid{V: lib.V{Name: "n183"}}})
	func() {
		type t45 struct {
			fseal
			*lib.Text
		}
		x := t45{fseal: fseal{}, Text: &lib.Text{Txt: "n184"}}
		show("t45", x)
		show("*t45", &x)
	}()
	show("t46", t46{fseal: fseal{}, t23: t23[int]{Holder: lib.NewHolder("n185"), t5: &t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n186"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n187"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}}})
	show("*t46", &t46{fseal: fseal{}, t23: t23[int]{Holder: lib.NewHolder("n188"), t5: &t5{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n189"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n190"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}, fseal: fseal{}}}})
	show("t47", t47{taker: taker{}, t39: t39[int]{t30: &t30{Mid: &mid.Mid{V: lib.V{Name: "n191"}}, t0: t0{Counter: lib.Counter{Count: 1}}}, t31: t31[int]{dec: dec{}, t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n192"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n193"}}}}}})
	show("*t47", &t47{taker: taker{}, t39: t39[int]{t30: &t30{Mid: &mid.Mid{V: lib.V{Name: "n194"}}, t0: t0{Counter: lib.Counter{Count: 1}}}, t31: t31[int]{dec: dec{}, t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n195"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n196"}}}}}})
	func() {
		type t48 struct {
			mid.Both
			t17[int]
		}
		x := t48{Both: mid.NewBoth("n197"), t17: t17[int]{t16: &t16{SealOnly: &lib.SealOnly{S: "n198"}, t0: &t0{Counter: lib.Counter{Count: 1}}}}}
		show("t48", x)
		show("*t48", &x)
	}()
	show("t49", t49{Both: mid.NewBoth("n199"), t36: t36{t30: &t30{Mid: &mid.Mid{V: lib.V{Name: "n200"}}, t0: t0{Counter: lib.Counter{Count: 1}}}, t8: &t8{fseal: fseal{}, dec: &dec{}}}})
	show("*t49", &t49{Both: mid.NewBoth("n201"), t36: t36{t30: &t30{Mid: &mid.Mid{V: lib.V{Name: "n202"}}, t0: t0{Counter: lib.Counter{Count: 1}}}, t8: &t8{fseal: fseal{}, dec: &dec{}}}})
	func() {
		type t50 struct {
			lib.SealOnly
			t44
		}
		x := t50{SealOnly: lib.SealOnly{S: "n203"}, t44: t44{t19: &t19{Counter: lib.Counter{Count: 1}, Gen: lib.Gen[int]{V: lib.V{Name: "n204"}}}, Mid: &mid.Mid{V: lib.V{Name: "n205"}}}}
		show("t50", x)
		show("*t50", &x)
	}()
	func() {
		type t51 struct{ t34 }
		x := t51{t34: t34{Twice: mid.NewTwice("n206"), t4: &t4[int]{t1: &t1{taker: taker{}, Sealed: lib.V{Name: "n207"}}, t2: &t2{t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n208"}}, GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n209"}}}, PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 5}}}}}
		show("t51", x)
		show("*t51", &x)
	}()
	show("t52", t52{Counter: &lib.Counter{Count: 2}, t14: t14{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n210"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n211"}}}, t1: &t1{taker: taker{}, Sealed: lib.V{Name: "n212"}}}})
	show("*t52", &t52{Counter: &lib.Counter{Count: 2}, t14: t14{t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n213"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n214"}}}, t1: &t1{taker: taker{}, Sealed: lib.V{Name: "n215"}}}})
	show("t53", t53{Counter: &lib.Counter{Count: 2}, t36: t36{t30: &t30{Mid: &mid.Mid{V: lib.V{Name: "n216"}}, t0: t0{Counter: lib.Counter{Count: 1}}}, t8: &t8{fseal: fseal{}, dec: &dec{}}}})
	show("*t53", &t53{Counter: &lib.Counter{Count: 2}, t36: t36{t30: &t30{Mid: &mid.Mid{V: lib.V{Name: "n217"}}, t0: t0{Counter: lib.Counter{Count: 1}}}, t8: &t8{fseal: fseal{}, dec: &dec{}}}})
	show("t54", t54{dec: dec{}, Both: mid.NewBoth("n218")})
	show("*t54", &t54{dec: dec{}, Both: mid.NewBoth("n219")})
	show("t55[int]", t55[int]{Mid: &mid.Mid{V: lib.V{Name: "n220"}}})
	show("*t55[int]", &t55[int]{Mid: &mid.Mid{V: lib.V{Name: "n221"}}})
	show("t56", t56{Text: &lib.Text{Txt: "n222"}, SealOnly: lib.SealOnly{S: "n223"}})
	show("*t56", &t56{Text: &lib.Text{Txt: "n224"}, SealOnly: lib.SealOnly{S: "n225"}})
	show("t57", t57{t32: t32{t31: t31[int]{dec: dec{}, t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n226"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n227"}}}}, Sealed: lib.V{Name: "n228"}}, Counter: lib.Counter{Count: 1}})
	show("*t57", &t57{t32: t32{t31: t31[int]{dec: dec{}, t3: t3[int]{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n229"}}, t0: t0{Counter: lib.Counter{Count: 1}}, t1: t1{taker: taker{}, Sealed: lib.V{Name: "n230"}}}}, Sealed: lib.V{Name: "n231"}}, Counter: lib.Counter{Count: 1}})
	show("t58", t58{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n232"}}, Counter: lib.Counter{Count: 1}})
	show("*t58", &t58{GTwice: mid.GTwice[int]{Counter: &lib.Counter{Count: 7}, Text: lib.Text{Txt: "n233"}}, Counter: lib.Counter{Count: 1}})
	show("t59", t59{t54: t54{dec: dec{}, Both: mid.NewBoth("n234")}, Holder: lib.NewHolder("n235")})
	show("*t59", &t59{t54: t54{dec: dec{}, Both: mid.NewBoth("n236")}, Holder: lib.NewHolder("n237")})
}
