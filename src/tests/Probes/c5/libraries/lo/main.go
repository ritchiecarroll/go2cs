package main

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/samber/lo"
	lom "github.com/samber/lo/mutable"
	lop "github.com/samber/lo/parallel"
)

type foo struct {
	bar string
	n   int
}

func main() {
	fmt.Println(lo.Uniq([]string{"Samuel", "John", "Samuel"}))
	fmt.Println(lo.Filter([]int{1, 2, 3, 4}, func(x int, i int) bool { return x%2 == 0 }), lo.Map([]int64{1, 2, 3}, func(x int64, i int) string { return strconv.FormatInt(x, 10) }))
	fmt.Println(lop.Map([]int64{1, 2, 3, 4}, func(x int64, _ int) string { return strconv.FormatInt(x*2, 10) }))
	fmt.Println(lo.FilterMap([]string{"cpu", "gpu", "mouse"}, func(x string, _ int) (string, bool) { return "xpu", strings.HasSuffix(x, "pu") }))
	fmt.Println(lo.FlatMap([]int64{0, 1, 2}, func(x int64, _ int) []string {
		return lo.Times(2, func(int) string { return strconv.FormatInt(x, 10) })
	}))
	fmt.Println(lo.Reduce([]int{1, 2, 3, 4}, func(agg int, item int, _ int) int { return agg + item }, 0), lo.ReduceRight([][]int{{0, 1}, {2, 3}}, func(agg []int, item []int, _ int) []int { return append(agg, item...) }, []int{}))
	g := lo.GroupBy([]int{0, 1, 2, 3, 4, 5}, func(i int) int { return i % 3 })
	fmt.Println(g, lo.PartitionBy([]int{-2, -1, 0, 1, 2}, func(x int) string { return lo.Ternary(x < 0, "neg", lo.If(x%2 == 0, "even").Else("odd")) }))
	fmt.Println(lo.Chunk([]int{0, 1, 2, 3, 4}, 2), lo.Flatten([][]int{{0, 1}, {2}}), lo.Interleave([]int{1, 4}, []int{2, 5}, []int{3}))
	fmt.Println(lo.KeyBy([]string{"a", "aa"}, func(s string) int { return len(s) }), lo.Associate([]*foo{{"baz", 1}, {"qux", 2}}, func(f *foo) (string, int) { return f.bar, f.n }))
	fmt.Println(lo.Drop([]int{0, 1, 2, 3}, 2), lo.DropRightWhile([]string{"a", "aa", "a"}, func(s string) bool { return len(s) <= 1 }), lo.Compact([]string{"", "foo", ""}), lo.Slice([]int{0, 1, 2}, 1, 9), lo.Replace([]int{0, 1, 0}, 0, 42, 1))
	lst := []int{0, 1, 2, 3}
	lom.Reverse(lst)
	fmt.Println(lst, lo.Count([]int{1, 5, 1}, 1), lo.CountValues([]string{"foo", "bar", "bar"}), lo.IsSorted([]int{0, 1}))
	keys := lo.Keys(map[string]int{"foo": 1, "bar": 2})
	slices.Sort(keys)
	fmt.Println(keys, lo.PickBy(map[string]int{"foo": 1, "bar": 2}, func(k string, v int) bool { return v%2 == 1 }), lo.Invert(map[string]int{"a": 1}), lo.Assign(map[string]int{"a": 1}, map[string]int{"a": 3, "c": 4}), lo.ValueOr(map[string]int{}, "x", 9))
	fmt.Println(lo.Entries(map[string]int{"foo": 1}), lo.FromPairs([]lo.Entry[string, int]{{Key: "k", Value: 1}}), lo.MapValues(map[int]int{1: 2}, func(v, k int) string { return fmt.Sprint(v, k) }))
	fmt.Println(lo.Zip2([]string{"a", "b"}, []int{1}), lo.T3(1, "x", 2.5))
	x, y := lo.Unzip2([]lo.Tuple2[string, int]{{A: "a", B: 1}, {A: "b", B: 2}})
	fmt.Println(x, y, lo.CrossJoin2([]string{"hello"}, []int{1, 2}))
	fmt.Println(lo.Contains([]int{0, 1}, 1), lo.Every([]int{0, 1}, []int{0, 2}), lo.Some([]int{0, 1}, []int{0, 2}), lo.Intersect([]int{0, 1, 2}, []int{2, 0}), lo.Union([]int{0, 1}, []int{1, 9}))
	l, r := lo.Difference([]int{0, 1, 2}, []int{0, 2, 6})
	fmt.Println(l, r, lo.IndexOf([]int{5, 6}, 6))
	v, ok := lo.Find([]string{"a", "b"}, func(s string) bool { return s == "b" })
	fmt.Println(v, ok, lo.Min([]int{3, 1}), lo.Max([]float64{1.5, 2}), lo.MaxBy([]foo{{"a", 1}, {"b", 3}}, func(a, b foo) bool { return a.n > b.n }), lo.Sum([]float64{1.5, 2}), lo.SumBy([]string{"a", "bb"}, func(s string) int { return len(s) }))
	fmt.Println(lo.Clamp(-10, 0, 5), lo.Range(4), lo.RangeWithSteps(0.0, 1.5, 0.5), lo.Mean([]int{2, 4}))
	fmt.Println(lo.PascalCase("hello_world 2x"), lo.SnakeCase("HelloWorld"), lo.KebabCase("helloWorld"), lo.Capitalize("PARIS"), lo.Words("helloWorld"), lo.Ellipsis("  Lorem Ipsum  ", 5), lo.Substring("hello", -4, 3), lo.RuneLength("héé"), lo.ChunkString("123456", 4))
	p := lo.ToPtr("x")
	fmt.Println(*p, lo.FromPtr[string](nil) == "", lo.FromPtrOr(nil, 7), lo.IsNil((*int)(nil)), lo.IsEmpty(foo{}), lo.EmptyableToPtr(""), lo.Empty[foo]())
	cv, cok := lo.Coalesce(0, 3, 4)
	fmt.Println(cv, cok, lo.Partial(func(a, b int) int { return a - b }, 5)(3))
	i, err := lo.Attempt(5, func(i int) error { return lo.Ternary(i == 2, nil, errors.New("e")) })
	fmt.Println(i, err)
	e2 := lo.Try(func() error { panic("x") })
	val, ok2 := lo.TryOr(func() (string, error) { panic("error") }, "hello")
	fmt.Println(e2, val, ok2, lo.Must(strconv.Atoi("5")))
	func() {
		defer func() { fmt.Println("recovered", recover()) }()
		lo.Must0(errors.New("bad"), "with %s", "format")
	}()
	calls := 0
	deb, cancel := lo.NewDebounce(20*time.Millisecond, func() { calls++ })
	for range 5 {
		deb()
	}
	time.Sleep(200 * time.Millisecond)
	cancel()
	fmt.Println(calls, <-lo.Async(func() int { return 8 }))
	res, tok := lo.ErrorsAs[*strconv.NumError](func() error { _, e := strconv.Atoi("z"); return e }())
	fmt.Println(res, tok)
	ch := lo.SliceToChannel(2, []int{1, 2, 3})
	fmt.Println(lo.ChannelToSlice(ch), lo.Switch[int, string](2).Case(1, "1").Case(2, "2").Default("3"))
}
