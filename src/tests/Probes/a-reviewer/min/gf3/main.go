// A method named _, a method expression of a type written in place, a run-time panic recovered as an error, NaN keys.
package main

import (
	"bytes"
	"fmt"
	"math"
	"strings"
)

type T struct{ n int }

func (T) _()         {}
func (T) _(int)      {}
func (t T) N() int   { return t.n }
func (t *T) Inc()    { t.n++ }
func (*T) _() string { return "" }

type namer interface{ Name() string }
type dog struct{ name string }

func (d dog) Name() string     { return d.name }
func (d *dog) Rename(s string) { d.name = s }

func caught(f func()) (out string) {
	defer func() {
		r := recover()
		err, isErr := r.(error)
		_, isStringer := r.(fmt.Stringer)
		rt, isRuntime := r.(interface{ RuntimeError() })
		out = fmt.Sprint(isErr, isStringer, isRuntime, rt != nil)
		if isErr {
			out += " " + err.Error()
		} else {
			out += fmt.Sprintf(" %T %v", r, r)
		}
	}()
	f()
	return "no panic"
}

func main() {
	t := T{4}
	t.Inc()
	fmt.Println("01", t.N(), T.N(t), (*T).N(&t))

	f1 := struct{ dog }.Name
	f2 := (*struct{ dog }).Rename
	f3 := interface{ Name() string }.Name
	f4 := struct{ *bytes.Buffer }.Len
	f5 := (*struct{ strings.Builder }).WriteString
	f6 := struct{ namer }.Name
	v := struct{ dog }{dog{"rex"}}
	f2(&v, "max")
	var sb struct{ strings.Builder }
	n, _ := f5(&sb, "abc")
	fmt.Println("02", f1(v), f3(dog{"d"}), f4(struct{ *bytes.Buffer }{bytes.NewBufferString("xy")}), n, sb.String(), f6(struct{ namer }{dog{"n"}}))
	fmt.Printf("03 %T %T %T\n", f1, f2, f3)

	var s []int
	var m map[string]int
	var p *T
	var i any = "s"
	zero := 0
	fmt.Println("04 index", caught(func() { _ = s[3] }))
	fmt.Println("05 nil map", caught(func() { m["k"] = 1 }))
	fmt.Println("06 nil pointer", caught(func() { _ = p.n }))
	fmt.Println("07 assertion", caught(func() { _ = i.(int) }))
	fmt.Println("08 divide", caught(func() { _ = 1 / zero }))
	fmt.Println("09 slice bounds", caught(func() { _ = s[1:zero] }))
	fmt.Println("10 unhashable", caught(func() { _ = map[any]int{[]int{1}: 1} }))
	fmt.Println("11 a string", caught(func() { panic("text") }))
	fmt.Println("12 an error", caught(func() { panic(fmt.Errorf("mine %d", 1)) }))
	fmt.Println("13 closed channel", caught(func() { c := make(chan int); close(c); close(c) }))
	fmt.Println("14 negative make", caught(func() { _ = make([]int, zero-1) }))
	fmt.Println("15 array conversion", caught(func() { _ = [4]int(s) }))

	nan := math.NaN()
	mf := map[float64]int{}
	mf[nan] = 1
	mf[nan] = 2
	mf[math.Float64frombits(math.Float64bits(nan)|1)] = 3
	mf[1] = 4
	_, found := mf[nan]
	delete(mf, nan)
	sum := 0
	nans := 0
	for k, v := range mf {
		sum += v
		if k != k {
			nans++
		}
	}
	fmt.Println("16 nan keys", len(mf), found, sum, nans)
	clear(mf)
	fmt.Println("17 after clear", len(mf))

	type key struct {
		f float64
		s string
	}
	mk := map[key]int{}
	mk[key{nan, "a"}]++
	mk[key{nan, "a"}]++
	mk[key{1, "a"}]++
	mk[key{1, "a"}]++
	ma := map[any]int{}
	ma[nan]++
	ma[nan]++
	ma[float32(nan)]++
	ma[[2]float64{nan, 1}]++
	ma[[2]float64{nan, 1}]++
	ma[complex(nan, 0)]++
	ma[complex(nan, 0)]++
	ma[1.5]++
	ma[1.5]++
	_, hit := ma[nan]
	marr := map[[1]float32]bool{{float32(nan)}: true, {float32(nan)}: true, {0}: true}
	fmt.Println("18 struct, interface and array keys", len(mk), mk[key{1, "a"}], mk[key{nan, "a"}], len(ma), ma[1.5], hit, len(marr))
	mz := map[float64]string{0: "zero"}
	negZero := math.Copysign(0, -1)
	mz[negZero] = "minus zero"
	fmt.Println("19 signed zero", len(mz), mz[0], any(nan) == any(nan), any(negZero) == any(0.0))
}
