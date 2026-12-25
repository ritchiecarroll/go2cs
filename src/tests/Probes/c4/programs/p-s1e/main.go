package main

import (
	"fmt"
	"sort"
	"time"
)

func Sorted[T sort.Interface](x T) T { sort.Sort(x); return x }
func E[T error](x T) string           { return x.Error() }

func main() { fmt.Println(Sorted(sort.IntSlice{3, 1}), time.Second) }
