package main

import (
	"fmt"

	"example.com/f4r/forked/slog"
)

func main() {
	l := slog.Levels{}
	fmt.Println(l.Max())
}
