package main

import "fmt"

func which(v any) string {
	switch v.(type) {
	case chan [2]int:
		return "both"
	case <-chan [2]int:
		return "recv"
	case chan<- [2]int:
		return "send"
	}
	return "none"
}

func main() {
	c := make(chan [2]int, 1)
	var r <-chan [2]int = c
	var s chan<- [2]int = c
	fmt.Println(which(c), which(r), which(s))
	_, ok := any(r).(chan [2]int)
	fmt.Println(ok)
}
