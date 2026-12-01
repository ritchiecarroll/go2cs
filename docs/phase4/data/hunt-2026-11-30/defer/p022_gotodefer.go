package main

import "fmt"

func loop() (out []int) {
	i := 0
again:
	if i < 3 {
		defer func(v int) { out = append(out, v) }(i)
		i++
		goto again
	}
	return nil
}

func search(grid [][]int, want int) (int, int) {
	for r, row := range grid {
		for c, v := range row {
			if v == want {
				goto found
			}
			_ = c
			continue
		found:
			return r, c
		}
	}
	return -1, -1
}

func main() {
	fmt.Println(loop())
	fmt.Println(search([][]int{{1, 2}, {3, 4}}, 4))
	fmt.Println(search([][]int{{1, 2}, {3, 4}}, 9))
	k := 0
outer:
	for {
		switch {
		case k > 3:
			break outer
		case k%2 == 0:
			k++
			continue outer
		}
		fmt.Println("odd", k)
		k++
	}
	fmt.Println("done", k)
}
