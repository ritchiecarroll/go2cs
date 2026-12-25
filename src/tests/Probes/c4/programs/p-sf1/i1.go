package main

import "sf1/lib"
func i1() { m, n := map[string]int{"a": 1}, map[string]int{"b": 2}; println(len(lib.Join(lib.Maps[string, int]{}, m, n))) }