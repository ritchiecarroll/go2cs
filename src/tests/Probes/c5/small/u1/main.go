package main

import (
	"fmt"

	"example.com/u1/2019-08-15/reg"
	"example.com/u1/42wim/sig"
)

func main() { t := &sig.T{}; fmt.Println(reg.Name(), t.Inc()) }
