package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

func Clamp[T cmp.Ordered](v, lo, hi T) T { return max(lo, min(v, hi)) }

type Person struct {
	Name string
	Age  int
}

func main() {
	fmt.Println(Clamp(5, 1, 3), Clamp("m", "a", "k"), Clamp(2.5, 0, 10))
	fmt.Println(min(math.NaN(), 1) , max(-0.0, 0.0), min(0.0, -0.0))
	ps := []Person{{"b", 30}, {"a", 30}, {"c", 20}}
	slices.SortStableFunc(ps, func(x, y Person) int { return cmp.Compare(x.Age, y.Age) })
	fmt.Println(ps)
	fmt.Println(slices.Max([]string{"x", "yy", "z"}), slices.Index([]float64{1, math.NaN()}, math.NaN()))
	fmt.Println(cmp.Compare(math.NaN(), 0), cmp.Less(math.NaN(), math.Inf(-1)))
	i, found := slices.BinarySearch([]int{1, 3, 5}, 4)
	fmt.Println(i, found)
}
