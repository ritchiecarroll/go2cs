// Review probe: a pointer to a generic struct that has its own seal beside another package's, asserted in that package.
package main

import (
	"fmt"

	"go2cs/P3U6/hub"
	"go2cs/P3U6/lib"
)

type own struct{ lib.Sealed }

func (own) seal() string { return "own" }

type plainBox[T any] struct {
	lib.Sealed
	item T
}

type gen[T any] struct {
	lib.Sealed
	item T
}

func (g gen[T]) seal() string { return fmt.Sprint("gen ", g.item) }

type genOver[T any] struct{ own }

type genPtr[T any] struct {
	*own
	item T
}

type genDual[T any] struct {
	lib.Sealed
	hub.Sealer
	item T
}

func main() {
	v := lib.V{Name: "v"}
	t := hub.Thing{Name: "t"}
	o := own{v}
	fmt.Println("01 control, no own seal, value:", lib.Ask(plainBox[int]{v, 1}))
	fmt.Println("02 control, no own seal, pointer:", lib.Ask(&plainBox[int]{v, 1}))
	fmt.Println("03 control, not generic, pointer:", lib.Ask(&o))
	fmt.Println("04 gen value:", lib.Ask(gen[int]{v, 1}))
	fmt.Println("05 gen pointer:", lib.Ask(&gen[int]{v, 1}))
	fmt.Println("06 genOver value:", lib.Ask(genOver[int]{o}))
	fmt.Println("07 genOver pointer:", lib.Ask(&genOver[int]{o}))
	fmt.Println("08 genPtr value:", lib.Ask(genPtr[int]{&o, 2}))
	fmt.Println("09 genPtr pointer:", lib.Ask(&genPtr[int]{&o, 2}))
	fmt.Println("10 genDual value:", lib.Ask(genDual[int]{v, t, 3}), hub.Ask(genDual[int]{v, t, 3}))
	fmt.Println("11 genDual pointer:", lib.Ask(&genDual[int]{v, t, 3}), hub.Ask(&genDual[int]{v, t, 3}))
	var s lib.Sealed = &genOver[string]{o}
	fmt.Println("12 genOver pointer as lib.Sealed:", lib.Seal(s), lib.Ask(s), lib.SealOnly(s))
	var a any = &gen[string]{v, "s"}
	_, isSealed := a.(lib.Sealed)
	_, isOnly := a.(lib.Only)
	fmt.Println("13 gen pointer asserted here:", isSealed, isOnly)
}
