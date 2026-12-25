package main

import (
	"fmt"
	"strings"
)

func lookup[T any | string](m map[string]T, key string) (T, string, bool) {
	if v, ok := m[key]; ok {
		return v, key, true
	}
	for k, v := range m {
		if strings.EqualFold(k, key) {
			return v, k, true
		}
	}
	var s T
	return s, "", false
}

func main() {
	v, k, ok := lookup(map[string]any{"Suffixes": 3}, "suffixes")
	fmt.Println(v, k, ok)
	s, k, ok := lookup(map[string]string{"A": "b"}, "a")
	fmt.Println(s, k, ok)
}
