package main

import "fmt"

const third = 1.0/3 + 2i/3
const typed complex64 = 1.0/3 + 2i/3
const whole = 5

type ratio float32

func show(x any) { fmt.Printf("%T %v\n", x, x) }

// The parts of an untyped complex constant are float64 where nothing gives them another type.
func main() {
	const local = 0.1 + 0.2i
	fmt.Println(real(third), imag(third), real(third+local), imag(-third))
	show(real(third))
	show(imag(local))
	show(real('a'))
	show(imag(2i))
	show(real(whole))
	show(real(1.0/3 + 0i))
	show(real(typed))
	show(imag(typed))

	x := real(third)
	var f float32 = imag(third)
	var r ratio = real(third)
	show(x)
	show(f)
	show(r)
	show(float32(real(third)))
	show(2 * real(third))
	show(x * real(third))
	show(f * imag(third))

	list := []any{real(third), imag(third)}
	floats := []float64{real(third), imag(third)}
	fmt.Println(list, floats, min(real(third), x), x == real(third))

	v := complex(real(third), 2)
	show(v)
	show(real(v))
	v64 := complex64(v)
	show(real(v64))

	writtenParts()
}
