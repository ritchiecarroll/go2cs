package main

import (
	"fmt"
	"time"
)

func F[T fmt.Stringer](x T) string { return x.String() }

func main() { fmt.Println(F(3 * time.Second)) }
