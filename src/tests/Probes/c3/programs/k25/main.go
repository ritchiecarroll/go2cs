package main

import "fmt"

const tenth, half, big = 0.1, 0.5, 1 << 53

type temp float32

func main() {
	f := float32(0.1)
	switch f {
	case half:
		fmt.Println("half")
	case tenth:
		fmt.Println("tenth")
	default:
		fmt.Println("none")
	}
	switch t := temp(0.1); t {
	case tenth, half:
		fmt.Println("tenth")
	default:
		fmt.Println("none")
	}
	n := int64(1<<53 + 1)
	const bf = 9007199254740992.0
	switch n {
	case bf:
		fmt.Println("big")
	default:
		fmt.Println("other")
	}
	switch f {
	case 0.1:
		fmt.Println("literal")
	}
	var e any = f
	switch e {
	case float32(tenth):
		fmt.Println("any")
	}
	fmt.Println(map[float32]int{tenth: 1}[f], f == tenth, []float32{tenth}[0] == f)
}
