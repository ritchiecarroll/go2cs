package main

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/olekukonko/tablewriter"
)

type inner struct {
	X int
	y string
}

type T struct {
	Name string
	In   inner
	P    *inner
	S    []string
	M    map[string]any
	F    float64
	I    any
	When time.Time
	Err  error
	A    [2]bool
	B    []byte
	fn   int
}

type eq struct{ v string }

func (a eq) Equal(b eq) bool { return strings.EqualFold(a.v, b.v) }

func diff(name string, a, b any, o ...cmp.Option) {
	// cmp writes either a space or a no-break space at random
	fmt.Printf("== %s equal=%v\n%s", name, cmp.Equal(a, b, o...), strings.ReplaceAll(cmp.Diff(a, b, o...), "\u00a0", " "))
}

func main() {
	all := cmp.AllowUnexported(T{}, inner{})
	x := T{Name: "a", In: inner{1, "p"}, P: &inner{2, "q"}, S: []string{"a", "b", "c", "d"}, M: map[string]any{"k": 1, "z": []int{1, 2}}, F: 1, I: 5, When: time.Unix(0, 0).UTC(), Err: errors.New("e"), B: []byte("hello world, this is bytes")}
	y := x
	y.Name, y.In.y, y.P, y.S, y.M, y.F, y.I, y.A, y.B = "b", "P", &inner{3, "q"}, []string{"a", "c", "d", "e"}, map[string]any{"k": 2, "z": []int{1, 3}, "new": nil}, 1.0000001, "5", [2]bool{false, true}, []byte("hello World, this is bytes")
	diff("struct", x, y, all, cmpopts.EquateErrors())
	diff("same", x, x, all, cmpopts.EquateErrors())
	diff("approx", 1.0, 1.0000001, cmpopts.EquateApprox(0, 1e-3))
	diff("nan", []float64{math.NaN(), 1}, []float64{math.NaN(), 1}, cmpopts.EquateNaNs())
	diff("sort", []int{3, 1, 2}, []int{1, 2, 3}, cmpopts.SortSlices(func(a, b int) bool { return a < b }))
	diff("sorted maps", map[int]string{1: "a", 2: "b"}, map[int]string{1: "a", 2: "c"}, cmpopts.SortMaps(func(a, b int) bool { return a < b }))
	diff("ignore", x, y, all, cmpopts.IgnoreFields(T{}, "Name", "In", "P", "S", "M", "F", "I", "A", "B"), cmpopts.EquateErrors())
	diff("empty", []int(nil), []int{}, cmpopts.EquateEmpty())
	diff("nil", []int(nil), []int{})
	diff("equal method", eq{"A"}, eq{"a"})
	diff("transform", "a b c", "a x c", cmpopts.AcyclicTransformer("fields", strings.Fields))
	diff("text", strings.Repeat("line\n", 5)+"old\nline\n", strings.Repeat("line\n", 5)+"new\nline\n")
	diff("path", x, y, all, cmp.FilterPath(func(p cmp.Path) bool { return !strings.HasPrefix(p.String(), "In") }, cmp.Ignore()))
	diff("types", any(1), any(int64(1)))
	diff("long", make([]int, 40), append(make([]int, 39), 7))
	func() {
		defer func() { fmt.Println(strings.SplitN(fmt.Sprint(recover()), "\n", 2)[0]) }()
		cmp.Equal(x, y)
	}()
	var sb strings.Builder
	tw := tablewriter.NewWriter(&sb)
	tw.SetHeader([]string{"Name", "Sign", "Rating"})
	tw.SetFooter([]string{"", "Total", "$146.93"})
	tw.SetCaption(true, "A caption")
	for _, v := range [][]string{{"A", "The Good\nTwo lines", "500"}, {"B", "The Very very Bad Man with a long text that wraps", "288"}, {"C", "日本 é", "1.5"}} {
		tw.Append(v)
	}
	tw.Render()
	tw = tablewriter.NewWriter(&sb)
	tw.SetBorder(false)
	tw.SetAutoMergeCells(true)
	tw.SetRowLine(true)
	tw.SetColumnAlignment([]int{tablewriter.ALIGN_RIGHT, tablewriter.ALIGN_CENTER})
	tw.AppendBulk([][]string{{"x", "1"}, {"x", "22"}, {"y", "333"}})
	tw.Render()
	fmt.Print(sb.String())
}
