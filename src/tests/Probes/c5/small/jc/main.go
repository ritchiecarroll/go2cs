package main

import (
	"fmt"

	"example.com/jc/42wim/httpsig"
)

type loud struct{ httpsig.Signer }

func main() {
	s := httpsig.New("hmac")
	fmt.Println(s.Sign("a"))
	l := loud{s}
	fmt.Printf("%T %s %v\n", s, l.Sign("b"), httpsig.Alg("x"))
	var v any = s
	_, ok := v.(httpsig.Signer)
	fmt.Println(ok)
}
