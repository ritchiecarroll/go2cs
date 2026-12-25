package main

import (
	"fmt"
	"strconv"
)

func main() {
	for n, _ := strconv.Atoi("0"); n < 2; n++ {
		fmt.Println(n)
	}
}
