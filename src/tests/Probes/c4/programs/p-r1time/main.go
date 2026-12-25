package main

import (
	"fmt"
	"strings"
	"time"
)

func Join[T fmt.Stringer](xs []T) string {
	var p []string
	for _, x := range xs { p = append(p, x.String()) }
	return strings.Join(p, ",")
}

func main() { fmt.Println(Join([]time.Month{1, 2}), Join([]time.Time{time.Unix(0, 0).UTC()})) }
