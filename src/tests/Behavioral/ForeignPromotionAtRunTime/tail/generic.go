package tail

import (
	"fmt"

	"ForeignPromotionAtRunTime/tail/lib"
)

type gA struct{ lib.V }
type gB struct{ *lib.V }

func generic() {
	s := lib.V{N: 1}
	fmt.Println("S:", lib.Try(s, 5))
	fmt.Println("*S:", lib.Try(&s, 5))
	fmt.Println("A:", lib.Try(gA{s}, 5))
	fmt.Println("*A:", lib.Try(&gA{s}, 5))
	fmt.Println("B:", lib.Try(gB{&s}, 5))
	fmt.Println("A string:", lib.Try(gA{s}, "x"))
}
