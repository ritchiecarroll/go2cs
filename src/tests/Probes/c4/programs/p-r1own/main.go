package main

import (
	"fmt"
	"time"
)

type named interface{ String() string }

func F[T named](x T) string { return x.String() }

func main() { fmt.Println(F(3 * time.Second)) }
