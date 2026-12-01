package main

import "fmt"

func main() {
	ch := make(chan int, 10)
	for i := 0; i < 6; i++ {
		ch <- i
	}
	close(ch)
	// break inside select only leaves the select
	n := 0
	for n < 8 {
		n++
		select {
		case v, ok := <-ch:
			if !ok {
				fmt.Println("closed at", n)
				break
			}
			if v == 2 {
				break
			}
			fmt.Println("got", v)
		}
		fmt.Println("after select", n)
	}
	// labeled break out of loop from select
	ch2 := make(chan int, 3)
	ch2 <- 1
	ch2 <- 2
	ch2 <- 3
L:
	for {
		select {
		case v := <-ch2:
			if v == 2 {
				break L
			}
			fmt.Println("L got", v)
		}
	}
	fmt.Println("left L, remaining", len(ch2))
	// continue inside select
	ch3 := make(chan int, 4)
	for i := 0; i < 4; i++ {
		ch3 <- i
	}
	for i := 0; i < 4; i++ {
		select {
		case v := <-ch3:
			if v%2 == 0 {
				continue
			}
			fmt.Println("odd", v)
		default:
			fmt.Println("empty")
		}
		fmt.Println("tail", i)
	}
	// select with default inside labeled loop, break label from default
	cnt := 0
M:
	for {
		select {
		case <-make(chan int):
		default:
			cnt++
			if cnt == 3 {
				break M
			}
		}
	}
	fmt.Println("cnt", cnt)
	// switch inside select inside for: break in switch
	ch4 := make(chan int, 2)
	ch4 <- 5
	ch4 <- 6
	for i := 0; i < 2; i++ {
		select {
		case v := <-ch4:
			switch v {
			case 5:
				break
			}
			fmt.Println("sw-in-sel", v)
		}
	}
}
