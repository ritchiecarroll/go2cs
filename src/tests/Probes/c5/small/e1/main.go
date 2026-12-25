package main

import (
	"fmt"
	"unicode/utf8"
)

type WidthFunc func(string) int

var DefaultWidthFunc WidthFunc = utf8.RuneCountInString

func main() {
	p := &DefaultWidthFunc
	fmt.Println(DefaultWidthFunc("héé"), (*p)("ab"))
}
