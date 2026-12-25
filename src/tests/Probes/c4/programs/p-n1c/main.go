package main

import (
	"fmt"
	"time"
)

type Num interface {
	~int64
	fmt.Stringer
}

func add[T Num](a, b T) string { return (a + b).String() }

func main() { fmt.Println(add(time.Second, time.Hour)) }
