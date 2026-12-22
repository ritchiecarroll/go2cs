package main

import "fmt"

const five = 5

func viaGen[T any](v T) string {
	return fmt.Sprintf("%T %v", v, v)
}

func viaPair[T any](v, w T) string {
	return fmt.Sprintf("%T %v %T %v", v, v, w, w)
}

func viaAny(v any) string {
	return fmt.Sprintf("%T %v", v, v)
}

// An untyped integer constant handed to a type parameter is an int, whatever signs and parentheses are
// written around it.
func main() {
	fmt.Println("gen 5:", viaGen(5))
	fmt.Println("gen -5:", viaGen(-5))
	fmt.Println("gen (-5):", viaGen((-5)))
	fmt.Println("gen -(5):", viaGen(-(5)))
	fmt.Println("gen -(-5):", viaGen(-(-5)))
	fmt.Println("gen +(-5):", viaGen(+(-5)))
	fmt.Println("gen ^(-5):", viaGen(^(-5)))
	fmt.Println("gen -(+5):", viaGen(-(+5)))
	fmt.Println("gen -(^5):", viaGen(-(^5)))
	fmt.Println("gen -(-(-5)):", viaGen(-(-(-5))))
	fmt.Println("gen -(-(5)):", viaGen(-(-(5))))
	fmt.Println("gen (-(-5)):", viaGen((-(-5))))
	fmt.Println("gen - -5:", viaGen(- -5))
	fmt.Println("gen -five:", viaGen(-five))
	fmt.Println("gen -(-five):", viaGen(-(-five)))
	fmt.Println("gen -(1 + 2):", viaGen(-(1 + 2)))
	fmt.Println("gen -(-(1 + 2)):", viaGen(-(-(1 + 2))))
	fmt.Println("gen -(-5) + 1:", viaGen(-(-5)+1))
	fmt.Println("gen 1 - -(-5):", viaGen(1 - -(-5)))
	fmt.Println("gen -(-5.5):", viaGen(-(-5.5)))
	fmt.Println("gen -(-'a'):", viaGen(-(-'a')))
	fmt.Println("gen -(-0x7FFFFFFF):", viaGen(-(-0x7FFFFFFF)))
	fmt.Println("gen -(-0x80000000):", viaGen(-(-0x80000000)))
	fmt.Println("gen -(-0x100000000):", viaGen(-(-0x100000000)))
	fmt.Println("pair -(-5), -5:", viaPair(-(-5), -5))
	fmt.Println("pair int64(1), -(-5):", viaPair(int64(1), -(-5)))
	fmt.Println("any -(-5):", viaAny(-(-5)))
	fmt.Println("any +(-5):", viaAny(+(-5)))
	fmt.Println("any -(-(-5)):", viaAny(-(-(-5))))
	fmt.Println("conv any(-(-5)):", fmt.Sprintf("%T", any(-(-5))))

	var held any = -(-5)
	fmt.Printf("held %T %v\n", held, held)

	values := []any{-(-5), +(-5), -(-five)}
	fmt.Printf("values %T %T %T\n", values[0], values[1], values[2])
}
