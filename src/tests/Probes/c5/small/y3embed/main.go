package main

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

type cache[K comparable, V any] struct {
	sync.RWMutex
	m map[K]V
}

type stamp[T any] struct {
	time.Time
	v T
}

type inner struct{ sync.RWMutex }
type layered struct{ inner }

type decoder interface{ Decode() string }
type C struct{}

func (C) Decode() string { return "C" }

type T struct {
	C
	decoder
}

func main() {
	var c cache[string, int]
	_, ok := any(&c).(sync.Locker)
	fmt.Println(ok)
	var l layered
	_, ok = any(&l).(sync.Locker)
	fmt.Println(ok)
	s := stamp[int]{Time: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	j, err := json.Marshal(s)
	fmt.Println(string(j), err)
	fmt.Println(s)
	_, ok = any(T{}).(decoder)
	fmt.Println("tie", ok)
}
