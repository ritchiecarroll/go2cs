// A range clause that assigns (`for _, v = range s`) with v a variable of an interface type.
package main

import (
	"fmt"
	"iter"
	"maps"
)

type measured interface{ M() int }

type number int
type pair struct{ a, b int }
type cell struct{ n int }

func (n number) M() int { return int(n) }
func (p pair) M() int   { return p.a*10 + p.b }
func (c *cell) M() int {
	if c == nil {
		return -1
	}
	return c.n
}

// The store is all that needs T as a measured in each of these functions.
func ofSlice[T measured](s []T) (k int, v measured) {
	for k, v = range s {
	}
	return
}
func ofArray[T measured](s [3]T) (v measured) {
	for _, v = range s {
	}
	return
}
func ofArrayPointer[T measured](s *[3]T) (v measured) {
	for _, v = range s {
	}
	return
}
func ofCore[S ~[]T, T measured](s S) (v measured) {
	for _, v = range s {
	}
	return
}
func ofChannel[T measured](c chan T) (v measured) {
	for v = range c {
	}
	return
}
func ofKeys[T interface {
	comparable
	measured
}](m map[T]bool) (k measured) {
	for k = range m {
	}
	return
}
func ofPairs[T measured](s iter.Seq2[int, T]) (v measured) {
	for _, v = range s {
	}
	return
}
func ofField[T measured](s []T) measured {
	var held struct{ last measured }
	for _, held.last = range s {
	}
	return held.last
}
func ofElement[T measured](s []T) []measured {
	out := make([]measured, len(s))
	i := 0
	for i, out[len(s)-1-i] = range s {
	}
	return out
}
func inClosure[T measured](s []T) (v measured) {
	func() {
		for _, v = range s {
			if v.M() > 3 {
				break
			}
		}
	}()
	return
}

// The empty interface takes any T, and a nil pointer keeps its type.
func ofAny[T any](s []T) (v any) {
	for _, v = range s {
	}
	return
}
func ofCoreAny[S ~[]T, T any](s S) (v any) {
	for _, v = range s {
	}
	return
}

func channel[T any](s ...T) chan T {
	c := make(chan T, len(s))
	for _, v := range s {
		c <- v
	}
	close(c)
	return c
}

type numbers []number

func main() {
	k, v := ofSlice([]number{3, 4})
	fmt.Println("slice", k, v.M())
	fmt.Println("array", ofArray([3]pair{{1, 2}, {3, 4}, {5, 6}}).M(), ofArrayPointer(&[3]number{7, 8, 9}).M())
	fmt.Println("core", ofCore(numbers{1, 5}).M(), ofCore([]pair{{6, 7}}).M())
	fmt.Println("channel", ofChannel(channel[number](1, 2)).M())
	fmt.Println("keys", ofKeys(map[pair]bool{{1, 1}: true}).M())
	fmt.Println("pairs", ofPairs(maps.All(map[int]number{1: 6})).M())
	fmt.Println("field", ofField([]number{2, 3}).M(), ofElement([]number{5, 6})[1].M())
	fmt.Println("closure", inClosure([]number{2, 4, 6}).M())

	_, p := ofSlice([]*cell{{1}, {2}})
	_, q := ofSlice([]*cell{nil})
	fmt.Println("pointer", p.M(), q.M(), q == nil)
	fmt.Println("nil", ofAny([]*cell{nil}) == nil, ofCoreAny([]*cell{nil}) == nil, ofCore([]*cell{nil}) == nil)
	_, i := ofSlice([]measured{number(1), nil})
	fmt.Println("interface", i == nil)

	copies()
}
