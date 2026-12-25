package main

func pairs4[K, V any](k K, v V) []struct { Key K; Val V } { return []struct { Key K; Val V }{{k, v}} }
func plain4(e struct { Key string; Val int }) { println(e.Key, e.Val) }
func a4() { r := pairs4("a", 1); plain4(r[0]) }