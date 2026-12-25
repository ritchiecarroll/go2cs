package main

import (
	"bytes"
	"fmt"
	"math/big"
)

func F[T fmt.Stringer](x T) string { return x.String() }

func main() { fmt.Println(F(big.NewInt(5)), F(bytes.NewBufferString("x"))) }
