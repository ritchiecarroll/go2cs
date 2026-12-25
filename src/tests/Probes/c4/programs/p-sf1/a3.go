package main

func ga[K comparable, V any](k K, v V) []struct { K K; V V } { return []struct { K K; V V }{{k, v}} }
func gb[V any, K comparable](k K, v V) []struct { K K; V V } { return []struct { K K; V V }{{k, v}} }
func a3() { println(ga(1, "x")[0].V, gb[string, int](1, "y")[0].V) }