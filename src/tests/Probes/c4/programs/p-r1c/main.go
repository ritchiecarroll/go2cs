package main

import "fmt"

type day int

const pk = 1

func main() {
	const low = 0
	const high = 2
	const f = 3.0
	const r = 'a'
	const big = 5
	const b8 = 1
	const sum = low + high
	const typed int8 = 4
	const d day = 1
	fmt.Println([]string{low: "l", high: "h"}, len([]string{low: "l", high: "h"}))
	fmt.Println([...]string{high: "h", low: "l"})
	fmt.Println([4]int{low + 1: 7, high: 8})
	fmt.Println(len([]int{f: 1}), len([]int{r: 1}))
	fmt.Println(len([]int{big: 1, big + 1: 2, 1 << big: 3}))
	var x byte = b8
	fmt.Println(x, []int{b8: 3})
	fmt.Println([]int{sum: 1}, []int{typed: 1}, []int{d: 1}, []int{pk: 2}, []int{pk + low: 2})
	fmt.Println(map[int]string{low: "a", high: "b"}, map[any]string{low: "a"}, map[float64]int{low: 1, f: 2})
	fmt.Println([][2]int{high: {1, 2}}, []*int{low: nil, high: nil})
	func() {
		const low = 1
		fmt.Println([]string{low: "inner"})
	}()
	var i64 int64 = big
	var u uint = big
	fmt.Println(i64, u, []string{low: "a", "b", high: "c", "d"})
	const only8 = 3
	var z uint8 = only8
	fmt.Println(z, []int{only8: 1}, []int{-low: 1}, []int{(high): 1}, []int{len("abc"): 2, int(high): 1})
	const onlyKey64 = 3
	var w int64 = onlyKey64
	fmt.Println(w, []bool{onlyKey64: true})
	const dd = 2
	var ddv day = dd
	fmt.Println(ddv, [3]bool{dd: true})
}
