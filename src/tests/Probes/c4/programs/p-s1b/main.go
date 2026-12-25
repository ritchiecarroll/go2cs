package main

import (
	"fmt"
	"time"
)

func F[T fmt.Stringer](x T) string { return x.String() }

func main() { d := 3 * time.Second; var s fmt.Stringer = d; fmt.Println(F(d), s) }
