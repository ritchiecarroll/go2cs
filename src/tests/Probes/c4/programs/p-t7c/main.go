package main

import "fmt"

func ga[K comparable, V any](k K, v V) []struct{ K K; V V } { return []struct{ K K; V V }{{k, v}} }
func gb[V any, K comparable](k K, v V) []struct{ K K; V V } { return []struct{ K K; V V }{{k, v}} }

func main() { fmt.Println(ga("a", 1), gb("b", 2)) }
