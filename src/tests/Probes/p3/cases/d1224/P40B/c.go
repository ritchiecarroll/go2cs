package main

import (
	"fmt"

	"P40B/mid"
)

func c() {
	h := mid.New(4)
	r, ok := mid.As(h.R)
	one, _ := first(h.R)
	fmt.Println(6, h, r, ok, one, second(h.Rs[1]), len(h.Rs))
}
