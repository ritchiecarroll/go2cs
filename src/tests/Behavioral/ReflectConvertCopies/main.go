// reflect.Value.Convert gives a value of its own, as every conversion in Go does: a struct or an array that is converted shares no array
// with its source, whether the types are declared, unnamed or made by reflect.StructOf. A slice in it is shared, as in Go, and a
// nil pointer converted to an interface keeps its type.
package main

import (
	"fmt"
	"reflect"
)

type Arr [3]int
type Row struct{ A [2]int }
type Rows [2][2]int
type Shower interface{ Show() string }

func (r Row) Show() string { return fmt.Sprint("row", r.A) }

type Out struct {
	R  Row
	Rs [2]Row
	M  map[string]Row
	I  any
}
type C chan [2]int
type Deep struct {
	R  Row
	Aa [2][2]int
	S  []int
}
type Deep2 struct {
	R  Row
	Aa [2][2]int
	S  []int
}
type DeepN Deep

var k int

// both converts src to a type, writes to src, and then to a second copy of the result.
func both(name string, src reflect.Value, to reflect.Type) {
	write := func(v reflect.Value) {
		k++
		v.Field(0).Field(0).Index(1).SetInt(int64(k))
		v.Field(1).Index(1).Index(0).SetInt(int64(k))
		v.Field(2).Index(0).SetInt(int64(k))
	}
	d := src.Convert(to)
	write(src)
	n := reflect.New(to).Elem()
	n.Set(d)
	write(n)
	fmt.Println(name, d.Type(), d, src, n)
}

func p(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	made := reflect.StructOf([]reflect.StructField{{Name: "R", Type: reflect.TypeFor[Row]()}, {Name: "Aa", Type: reflect.TypeFor[[2][2]int]()}, {Name: "S", Type: reflect.TypeFor[[]int]()}})
	m := reflect.New(made).Elem()
	m.Field(2).Set(reflect.ValueOf([]int{1, 2}))
	dp := Deep{S: []int{4}}
	dv := reflect.ValueOf(&dp).Elem()
	both("made to declared", m, reflect.TypeFor[Deep]())
	both("declared to made", dv, made)
	both("declared to declared", dv, reflect.TypeFor[Deep2]())
	both("declared to defined", dv, reflect.TypeFor[DeepN]())
	both("to itself", dv, dv.Type())
	both("made to itself", m, made)

	a := [3]int{1, 2, 3}
	av := reflect.ValueOf(&a).Elem()
	p("array to named", func() any { d := av.Convert(reflect.TypeFor[Arr]()); a[0]++; return d })
	p("array to self", func() any { d := av.Convert(reflect.TypeFor[[3]int]()); a[0]++; return d })
	p("array to any", func() any { d := av.Convert(reflect.TypeFor[any]()); a[0]++; return fmt.Sprint(d, d.Elem().Type(), a) })
	n := Arr{4, 5, 6}
	p("named to array", func() any {
		d := reflect.ValueOf(&n).Elem().Convert(reflect.TypeFor[[3]int]())
		n[0]++
		return fmt.Sprint(d, n)
	})
	r := Row{[2]int{1, 2}}
	p("struct to interface", func() any {
		d := reflect.ValueOf(&r).Elem().Convert(reflect.TypeFor[Shower]())
		r.A[0]++
		return d.Interface().(Shower).Show() + r.Show()
	})
	rows := [][2]int{{1, 2}, {3, 4}}
	p("slice to array", func() any {
		d := reflect.ValueOf(rows).Convert(reflect.TypeFor[Rows]())
		rows[1][1]++
		return fmt.Sprint(d, rows)
	})
	rs := []Row{{[2]int{1, 2}}, {[2]int{3, 4}}}
	p("slice of structs to array", func() any {
		d := reflect.ValueOf(rs).Convert(reflect.TypeFor[[2]Row]())
		rs[1].A[1]++
		return fmt.Sprint(d, rs)
	})
	p("slice to pointer to array", func() any {
		d := reflect.ValueOf(rs).Convert(reflect.TypeFor[*[2]Row]()).Interface().(*[2]Row)
		rs[1].A[1]++
		return fmt.Sprint(*d, rs)
	})
	o := Out{R: r, Rs: [2]Row{r, r}, M: map[string]Row{"k": r}, I: r}
	ov := reflect.ValueOf(&o).Elem()
	un := reflect.TypeFor[struct{ A [2]int }]()
	p("field", func() any { d := ov.Field(0).Convert(un); o.R.A[0]++; return fmt.Sprint(d, o.R) })
	p("element", func() any { d := ov.Field(1).Index(1).Convert(un); o.Rs[1].A[0]++; return fmt.Sprint(d, o.Rs) })
	p("map value", func() any { d := ov.Field(2).MapIndex(reflect.ValueOf("k")).Convert(un); return fmt.Sprint(d, o.M) })
	p("held", func() any { d := ov.Field(3).Elem().Convert(un); return fmt.Sprint(d, o.I) })
	p("result of convert", func() any {
		d := ov.Field(0).Convert(un)
		e := d.Convert(reflect.TypeFor[Row]())
		x := reflect.New(un).Elem()
		x.Set(d)
		x.Field(0).Index(0).SetInt(77)
		return fmt.Sprint(d, e, x)
	})
	p("not settable", func() any { d := ov.Field(0).Convert(un); return d.CanSet() || d.CanAddr() })
	ch := make(chan [2]int, 1)
	p("chan", func() any {
		d := reflect.ValueOf(&ch).Elem().Convert(reflect.TypeFor[C]()).Interface().(C)
		d <- [2]int{1, 2}
		return <-ch
	})
	s := []int{1, 2}
	p("slice keeps", func() any { d := reflect.ValueOf(&s).Elem().Convert(reflect.TypeFor[[]int]()); s[0] = 9; return d })
	var np *Row
	p("nil pointer", func() any { return reflect.ValueOf(&np).Elem().Convert(reflect.TypeFor[*Row]()).IsNil() })
	p("nil to any", func() any {
		d := reflect.ValueOf(&np).Elem().Convert(reflect.TypeFor[any]())
		return fmt.Sprint(d.IsNil(), d.Elem().IsNil())
	})
	p("zero", func() any { return reflect.New(reflect.TypeFor[Row]()).Elem().Convert(un) })
}
