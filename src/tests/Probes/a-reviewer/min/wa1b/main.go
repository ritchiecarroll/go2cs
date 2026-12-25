package main

import "fmt"

type Small uint8

const small = 7
const three = 1 + 2
const typed Small = 1 + 2

func two[T any](a, b T) T     { return b }
func gvari[T any](v ...T) []T { return v }

func main() {
	fmt.Printf("01 cast on the expression %T\n", two(Small(5), Small(1+2)))
	fmt.Printf("02 type argument written %T\n", two[Small](Small(5), 1+2))
	fmt.Printf("03 named constant %T\n", two(Small(5), small))
	fmt.Printf("04 named constant that is an expression %T\n", two(Small(5), three))
	fmt.Printf("05 named constant in an expression %T\n", two(Small(5), small+1))
	fmt.Printf("06 literal in parentheses %T\n", two(Small(5), (3)))
	fmt.Printf("07 negated literal %T\n", two(Small(5), -(-3)))
	fmt.Printf("08 expression first %T\n", two(1+2, Small(5)))
	fmt.Printf("09 typed constant %T\n", two(Small(5), typed))
	fmt.Printf("10 shift %T\n", two(Small(5), 1<<3))
	fmt.Printf("11 rune arithmetic %T\n", two(Small(5), 'b'-'a'))
	fmt.Printf("12 variadic, cast %T\n", gvari(Small(5), Small(1+2)))
	fmt.Printf("13 variadic, type argument %T\n", gvari[Small](5, 1+2))
	fmt.Printf("14 variadic, named constant %T\n", gvari(Small(5), small))
	{
		x := two(Small(5), 200+50)
		x += 10
		fmt.Println("15 wrap, plain", x)
	}
	{
		x := two(Small(5), Small(200+50))
		x += 10
		fmt.Println("16 wrap, cast", x)
	}
	{
		x := two[Small](5, 200+50)
		x += 10
		fmt.Println("17 wrap, type argument", x)
	}
	{
		var a any = two(Small(5), 1+2)
		switch a.(type) {
		case Small:
			fmt.Println("19 switch: Small")
		case int32:
			fmt.Println("19 switch: int32")
		default:
			fmt.Printf("19 switch: %T\n", a)
		}
	}
}
