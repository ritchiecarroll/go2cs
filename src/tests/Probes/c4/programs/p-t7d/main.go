package main

import "fmt"

func pairs[K comparable, V any](k K, v V) []struct{ Key K; Val V } { return []struct{ Key K; Val V }{{k, v}} }
func plain(e struct{ Key string; Val int }) { fmt.Println(e.Key, e.Val) }

func main() { r := pairs("a", 1); plain(r[0]) }
