package main

import (
	"fmt"
	"time"
)

func S[T interface{ String() string }](t T) string { return t.String() }

func main() { fmt.Println(S(time.Second)) }
