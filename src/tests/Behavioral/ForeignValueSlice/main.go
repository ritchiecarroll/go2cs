// A generic function of another package that makes a slice, a map or a channel of its type parameter, or is taken as a
// value, instantiated with value types and func types that cannot implement its constraint in C#.
package main

import (
	"fmt"
	"reflect"
	"time"

	"ForeignValueSlice/lib"
	"ForeignValueSlice/mid"
)

type P struct{ n int }

func (p *P) String() string { return fmt.Sprint("P", p.n) }

type V struct{ n int }

func (v V) String() string { return fmt.Sprint("V", v.n) }

type H func(int) int

func (h H) Serve(v int) int { return h(v) * 10 }

type Text func(int) string

func (t Text) String() string { return t(3) }

type Double func(int) int

func (d Double) Map(v int) int { return d(v) }

func apply(f func(time.Duration) string, d time.Duration) string { return f(d) }

func each[T any](xs []T, f func(T) string) (out []string) {
	for _, x := range xs {
		out = append(out, f(x))
	}
	return
}

var table = map[string]func(time.Duration) string{"show": lib.Show[time.Duration], "lit": func(d time.Duration) string { return lib.Lit(d, d) }}

func get() func(time.Month) time.Month { return lib.Same[time.Month] }

func main() {
	fmt.Println(lib.Lit(time.Second, time.Minute), lib.Lit(&P{1}, &P{2}), lib.Lit(V{1}, V{2}))
	fmt.Println(lib.Outer(time.Second), lib.OuterTwo(time.March), lib.Outer(&P{3}))
	fmt.Println(lib.Zeros(time.Second, 2), lib.Zeros(V{4}, 2))
	fmt.Println(lib.Switch(time.Second), lib.Switch(V{4}))
	fmt.Println(lib.Inline(time.Second, time.Second), lib.Inline(time.Second, time.Minute), lib.Inline(V{1}, V{1}))
	fmt.Println(lib.Nested(time.Second), lib.Nested(&P{1}))

	fmt.Println(apply(lib.Show[time.Duration], time.Second), apply(lib.Show, time.Minute))
	fmt.Println(each([]time.Month{time.May, time.June}, lib.Show[time.Month]), each([]time.Month{time.May}, lib.Show))
	fmt.Println(table["show"](time.Hour), table["lit"](time.Hour), get()(time.April))
	var two func(a, b time.Month) (time.Month, string) = lib.Two
	m, s := two(time.May, time.June)
	fmt.Println(m, s)
	j := lib.Join[time.Month]
	fmt.Println(j([]time.Month{1, 2}), j(nil))
	many := lib.Many[time.Month]
	fmt.Println(many(","), many(",", 3, 4), many(";", []time.Month{5, 6}...))
	do := lib.Do[time.Duration]
	do(time.Second)
	funcTypes()
	containers()
	values()
	defer do(time.Minute)
	fmt.Printf("%T %T\n", do, two)
	a, b := lib.Show[time.Duration], lib.Show[time.Duration]
	fmt.Println(reflect.ValueOf(a).Pointer() == reflect.ValueOf(b).Pointer(), reflect.TypeOf(a))
	out := lib.Outer[time.Duration]
	lit := lib.Lit[time.Duration]
	fmt.Println(out(time.Second), lit(time.Second, time.Hour))
	r := lib.Run[H]
	fmt.Println(r(func(v int) int { return v + 1 }, 2), lib.Run[lib.HandlerFunc](lib.HandlerFunc(func(v int) int { return v + 1 }), 2))
	fmt.Println(lib.RunAll(2, H(func(v int) int { return v + 1 })), lib.RunAll(2, lib.HandlerFunc(func(v int) int { return v + 1 })))
	fv := lib.Show[V]
	fp := lib.Show[*P]
	fmt.Println(fv(V{7}), fp(&P{8}))
}

// funcTypes gives lib's generics a func type of this package and of mid.
func funcTypes() {
	t := Text(func(n int) string { return fmt.Sprint("t", n) })
	fmt.Println(lib.Names(t), lib.Names(mid.Name(func() string { return "x" })))
	fmt.Println(mid.Of("q"), mid.Pass(time.Minute), mid.Pass(t), mid.Value()(time.Hour))
	fmt.Println(lib.MapAll(Double(func(v int) int { return v * 2 }), []int{1, 2}))
	fmt.Println(lib.MapAll(lib.MapFunc[string](func(v string) string { return v + "!" }), []string{"a"}))
	fmt.Println(lib.Local(time.Second, time.Minute), lib.Local[time.Month](), lib.Local(t))
	f := lib.Local[Text]
	fmt.Println(f(t, t))
}

// containers gives lib's generics that make a map or a channel, themselves or through another generic, a value type.
func containers() {
	fmt.Println(lib.Printed(time.Second), lib.Printed(V{1}), lib.Printed(mid.Level(2)))
	fmt.Println(lib.Cleared(time.Second))
	fmt.Println(lib.Sent(time.Second), lib.Sent(V{2}), lib.Sent(Text(func(n int) string { return fmt.Sprint("t", n) })))
	fmt.Println(lib.Wrapped(time.Second), lib.Wrapped(V{3}), lib.Indexed(time.Second), lib.Indexed(mid.Level(4)))
	fmt.Println(mid.Twice(time.Second), mid.Twice(mid.Level(5)))
}

var topShow = lib.Show[time.Duration]

// values uses lib's generics as values that another package holds, as arguments and as method expressions.
func values() {
	fmt.Println(topShow(time.Second), mid.ShowDur(time.Minute), mid.ShowLevel(3))
	fmt.Println(mid.Table["show"](time.Second), mid.Table["print"](time.Second))
	fmt.Println(each([]mid.Level{1, 2}, lib.Show[mid.Level]), apply(mid.ShowDur, time.Hour))
	fmt.Println(level(lib.Same[mid.Level], 6))
	label := lib.Named[time.Duration].Label
	put := (*lib.Named[time.Duration]).Put
	n := lib.Named[time.Duration]{V: 1}
	put(&n, time.Minute)
	fmt.Println(label(n), n.Label(), lib.Named[mid.Level].Label(lib.Named[mid.Level]{V: 7}))
}

func level(f func(mid.Level) mid.Level, l mid.Level) mid.Level { return f(l) }
