package main

type names map[string]int
func fd1[K comparable, V any, M ~map[K]V](in map[K]V) M { var m M = in; _ = m; return M(in) }
func d1() { println(len(fd1[string, int, names](map[string]int{"a": 1}))) }