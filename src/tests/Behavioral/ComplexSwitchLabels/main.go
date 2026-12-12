package main

import "fmt"

func scale(beta complex128, c []complex128) {
	switch {
	case beta == 0:
		for j := range c {
			c[j] = 0
		}
	case beta != 1:
		for j := range c {
			c[j] *= beta
		}
	}
}

func scale64(beta complex64, c []complex64) {
	switch {
	case beta == 0:
		c[0] = 0
	case beta != 1:
		c[0] *= beta
	}
}

func main() {
	c := []complex128{1, 2i, 3}
	scale(2, c)
	fmt.Println(c)
	scale(1, c)
	fmt.Println(c)
	scale(0, c)
	fmt.Println(c)
	d := []complex64{3 + 1i}
	scale64(2i, d)
	fmt.Println(d)
	scale64(0, d)
	fmt.Println(d)
}

func tagged(c complex128) string {
	switch c {
	case 0:
		return "zero"
	case 1, 1i:
		return "unit"
	case complex(2, 3):
		return "two-three"
	}
	return "other"
}

func multi(c complex64) string {
	switch {
	case c == 0 || c == 1:
		return "small"
	case c != 2i:
		return "not-2i"
	}
	return "2i"
}

// iface switches on an interface tag with complex labels: each label is boxed at its own type.
func iface(v any) string {
	switch v {
	case 1 + 2i:
		return "c128"
	case complex64(3i):
		return "c64"
	}
	return "other"
}

func init() {
	fmt.Println(tagged(0), tagged(1i), tagged(2+3i), tagged(5))
	fmt.Println(iface(1+2i), iface(complex64(3i)), iface(complex64(1+2i)), iface(5))
	fmt.Println(multi(1), multi(3), multi(2i))
}
