package main

import (
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

type inner struct {
	A [3]int
	m map[string]int
}
type book struct {
	Title string
	Price float64
	Tags  []string
	In    *inner
	When  time.Time
	Any   any
	priv  int
}
type celsius float64

func (c celsius) Equal(d celsius) bool { return math.Abs(float64(c-d)) < 1 }

type reporter struct {
	path  cmp.Path
	lines []string
}

func (r *reporter) PushStep(s cmp.PathStep) { r.path = append(r.path, s) }
func (r *reporter) PopStep()                { r.path = r.path[:len(r.path)-1] }
func (r *reporter) Report(s cmp.Result) {
	if !s.Equal() {
		x, y := r.path.Last().Values()
		r.lines = append(r.lines, fmt.Sprintf("%#v: %v %v", r.path, x, y))
	}
}

func clean(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\u00a0", " "), "\t", " ")
}

func main() {
	t := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	a := book{Title: "Dune", Price: 9.5, Tags: []string{"sf", "old"}, In: &inner{A: [3]int{1, 2, 3}, m: map[string]int{"x": 1}}, When: t, Any: 5}
	b := a
	b.Tags = []string{"old", "sf"}
	b.Price = 9.5001
	b.In = &inner{A: [3]int{1, 2, 4}, m: map[string]int{"x": 2}}
	b.When = t.In(time.FixedZone("z", 3600))
	opts := cmp.Options{cmp.AllowUnexported(inner{}), cmpopts.IgnoreUnexported(book{}), cmpopts.EquateApprox(0, 0.01), cmpopts.SortSlices(func(x, y string) bool { return x < y })}
	fmt.Println(cmp.Equal(a, b, opts))
	r := &reporter{}
	cmp.Equal(a, b, opts, cmp.Reporter(r))
	fmt.Println(strings.Join(r.lines, "\n"))
	for _, l := range strings.Split(clean(cmp.Diff(a, b, opts)), "\n") {
		fmt.Println(strings.TrimSpace(l))
	}
	fmt.Println(cmp.Equal(celsius(20), celsius(20.5)), cmp.Equal([]int(nil), []int{}), cmp.Equal([]int(nil), []int{}, cmpopts.EquateEmpty()))
	fmt.Println(cmp.Equal(math.NaN(), math.NaN(), cmpopts.EquateNaNs()), cmp.Equal(fmt.Errorf("x: %w", io.EOF), io.EOF, cmpopts.EquateErrors()))
	fmt.Println(cmp.Equal("Abc", "aBC", cmp.Transformer("lower", strings.ToLower)), cmp.Equal(a, a, cmpopts.IgnoreFields(book{}, "In.m"), cmp.AllowUnexported(book{}, inner{})))
	fmt.Println(cmp.Equal(1, "1"), cmp.Equal(errors.New("a"), nil))
	func() {
		defer func() { fmt.Println(strings.Contains(fmt.Sprint(recover()), "consider using")) }()
		cmp.Equal(a, b)
	}()
	fmt.Println(clean(cmp.Diff("one\ntwo\nthree\n"+strings.Repeat("l\n", 8), "one\n2\nthree\n"+strings.Repeat("l\n", 8))))
}
