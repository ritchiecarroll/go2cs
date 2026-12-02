package main

import "fmt"

// The clause variable is handed to an outer local; the post statement then writes it.
func lastSeen[T ~[2]int](start T) T {
	var prev T
	for b := start; b[0] < 3; b[0]++ {
		prev = b
	}
	return prev
}

// The same with the write in the body after the hand-over.
func lastSeenBody[T ~[2]int](start T) T {
	var prev T
	for b := start; b[0] < 3; {
		prev = b
		b[0]++
	}
	return prev
}

// The hand-over appends to a slice.
func each[T ~[2]int](start T) []T {
	var out []T
	for b := start; b[0] < 3; b[0]++ {
		out = append(out, b)
	}
	return out
}

// The hand-over is a short declaration inside the body.
func declared[T ~[2]int](start T) []T {
	var out []T
	for b := start; b[0] < 3; b[0]++ {
		c := b
		c[1] += 100
		out = append(out, c)
	}
	return out
}

// The hand-over boxes into an interface.
func boxedAny[T ~[2]int](start T) any {
	var prev any
	for b := start; b[0] < 3; b[0]++ {
		prev = b
	}
	return prev
}

// A struct holding the type parameter.
type holder[T any] struct{ t T }

func lastHeld[T ~[2]int](start T) holder[T] {
	var prev holder[T]
	for h := (holder[T]{t: start}); h.t[0] < 3; h.t[0]++ {
		prev = h
	}
	return prev
}

// The concrete twin.
func lastSeenPlain(start [2]int) [2]int {
	var prev [2]int
	for b := start; b[0] < 3; b[0]++ {
		prev = b
	}
	return prev
}

type pair [2]int

func main() {
	x := [2]int{0, 1}
	fmt.Println("lastSeen", lastSeen(x), x)
	fmt.Println("lastSeenBody", lastSeenBody(x), x)
	fmt.Println("each", each(x), x)
	fmt.Println("declared", declared(x), x)
	fmt.Println("boxedAny", boxedAny(x), x)
	fmt.Println("lastHeld", lastHeld(x), x)
	fmt.Println("lastSeenPlain", lastSeenPlain(x), x)
	fmt.Println("named", lastSeen(pair{0, 5}), each(pair{0, 5}))
}
