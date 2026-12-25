package main

import (
	"fmt"
	"time"

	"ForeignValueProbe/lib"
)

func main() {
	fmt.Println(lib.IndexEq([]lib.ID{1, 2}, 2), lib.IndexEq([]time.Time{time.Unix(1, 0), time.Unix(2, 0)}, time.Unix(2, 0)))
	fmt.Println(lib.Makes(time.Second), lib.Hands(time.Minute))
	fmt.Println(lib.Sized(time.Second), lib.Valued(time.Second), lib.Asserted(time.Second))
	fmt.Println(lib.Capped(time.Second), lib.Unset(time.Second))
}
