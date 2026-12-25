// Package lib declares array types that package main defines types over.
package lib

import "fmt"

type Item struct {
	N int
	S string
}

type Key [4]byte

func (k Key) String() string { return fmt.Sprintf("key-%x", [4]byte(k)) }

type Arr [2]Item
type Grid [2][3]int
type Names [3]string
type Ptrs [2]*Item
type Funcs [2]func(int) int
type Of[T any] [3]T
type Maps [2]map[string]int

func Fill(k *Key, b byte) {
	for i := range k {
		k[i] = b
	}
}
