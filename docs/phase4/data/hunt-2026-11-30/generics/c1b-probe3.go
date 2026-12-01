package main

import "fmt"

func tag[T ~int | ~float64](v T) string {
	switch v {
	case 5:
		return "five"
	}
	return "other"
}

func main() { fmt.Println(tag(5), tag(2.5)) }
