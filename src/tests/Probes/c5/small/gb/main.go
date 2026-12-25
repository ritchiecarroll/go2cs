package main

import (
	"fmt"
	"time"
)

func hours[T interface {
	~int64
	String() string
}](v T) string {
	return v.String()
}
func main() { fmt.Println(hours(3 * time.Second)) }
