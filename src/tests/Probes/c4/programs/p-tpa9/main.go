package main

import (
	"fmt"
	"time"
)

func str[T fmt.Stringer](v T) string { return v.String() }

type Set[T fmt.Stringer] struct{ m []T }

func main() {
	fmt.Println(str(3*time.Second), str(time.March), Set[time.Duration]{[]time.Duration{1}}, str(time.Unix(0, 0).UTC()))
}
