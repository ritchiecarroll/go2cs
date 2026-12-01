package main

import "fmt"

func f(n int) (r int) {
	i := 0
loop:
	if i < n {
		r += i
		i++
		goto loop
	}
	return
}

func g(x int) string {
	if x < 0 {
		goto neg
	}
	if x == 0 {
		goto zero
	}
	return "pos"
neg:
	return "neg"
zero:
	return "zero"
}

func h() {
	i := 0
again:
	for j := 0; j < 3; j++ {
		if j == 1 && i < 2 {
			i++
			fmt.Println("restart", i)
			goto again
		}
		fmt.Println("h", i, j)
	}
}

func k() {
	n := 0
	{
		n++
		if n < 3 {
			goto end
		}
		fmt.Println("never")
	}
end:
	fmt.Println("k n", n)
}

func main() {
	fmt.Println(f(5), f(0))
	fmt.Println(g(-1), g(0), g(1))
	h()
	k()
	// goto inside a switch case to a label after the switch
	for _, v := range []int{1, 2, 3} {
		switch v {
		case 2:
			goto skip
		}
		fmt.Println("v", v)
	skip:
	}
	fmt.Println("done")
}
