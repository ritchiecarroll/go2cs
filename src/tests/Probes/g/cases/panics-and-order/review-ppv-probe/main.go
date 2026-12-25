package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
)

var values = []any{
	1e100, 5e-324, float32(1e-45), complex(math.Inf(1), math.NaN()), complex(0, math.Copysign(0, -1)),
	complex(math.Copysign(0, -1), math.Inf(-1)), float32(3.4028235e38), 1.7976931348623157e308, 123456.0, 1234567.0, 0.0001, 0.00001,
}

func main() {
	if len(os.Args) > 1 {
		i, _ := strconv.Atoi(os.Args[1])
		panic(values[i])
	}
	fmt.Println(len(values))
}
