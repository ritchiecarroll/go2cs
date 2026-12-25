package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"sort"
)

func main() {
	nan := math.NaN()
	a := []float64{3, nan, 1, math.Inf(-1), nan, 2, math.Copysign(0, -1), 0}
	b := slices.Clone(a)
	sort.Float64s(a)
	fmt.Println(a)
	slices.Sort(b)
	fmt.Println(b)
	fmt.Println(slices.Max([]float64{1, nan, 3}), slices.Min([]float64{1, nan, 3}))
	fmt.Println(slices.Max([]float64{1, 3}), slices.Min([]float64{math.Copysign(0, -1), 0}))
	fmt.Println(cmp.Compare(nan, 1.0), cmp.Compare(1.0, nan), cmp.Compare(nan, nan), cmp.Less(nan, 1.0))
	fmt.Println(sort.SearchFloat64s([]float64{1, 2, 3}, 2.5), sort.Float64sAreSorted(a))
	i, found := slices.BinarySearch([]float64{1, 2, 3}, nan)
	fmt.Println(i, found)
	fmt.Println(slices.IsSorted(b), slices.Compact([]float64{nan, nan, 1, 1}))
	fmt.Println(slices.Index(b, nan), slices.ContainsFunc(b, math.IsNaN))
	type P struct {
		N string
		V float64
	}
	ps := []P{{"a", 2}, {"b", nan}, {"c", 1}}
	slices.SortStableFunc(ps, func(x, y P) int { return cmp.Compare(x.V, y.V) })
	fmt.Println(ps)
}
