package main

import (
	"fmt"
	"math"
)

// Go divides complex numbers with the runtime's complex128div (complex64 through it): Smith's algorithm, then the
// C99 Annex G corrections when both parts come out NaN. A finite nonzero dividend over zero is infinite, an infinite
// dividend over a finite divisor is infinite, and a finite dividend over an infinite divisor is zero. The near misses
// (ordinary quotients, 0/0) must not change.

type C complex128

type C64 complex64

func main() {
	inf, nan := math.Inf(1), math.NaN()
	var z complex128
	fmt.Println("complex128 / 0:", complex(1, 0)/z, complex(0, 1)/z, complex(1, 1)/z, complex(-1, 2)/z, z/z)

	var z64 complex64
	fmt.Println("complex64 / 0:", complex64(complex(1, 0))/z64, complex64(complex(0, 1))/z64, complex64(complex(1, 1))/z64, z64/z64)

	fmt.Println("inf / finite:", complex(inf, 0)/complex(1, 1), complex(0, -inf)/complex(2, 0), complex(inf, inf)/complex(1, 1))
	fmt.Println("finite / inf:", complex(1, 1)/complex(inf, inf), complex(3, 4)/complex(inf, 0), complex(1, 1)/complex(0, -inf))
	fmt.Println("nan parts:", complex(nan, 1)/z, complex(nan, nan)/z, complex(1, 1)/complex(nan, 0))

	q := complex(1, 0)
	q /= z
	q64 := complex64(complex(0, -1))
	q64 /= z64
	fmt.Println("assign:", q, q64)

	fmt.Println("named:", C(complex(1, 0))/C(z), C64(complex(0, 1))/C64(z64), C(complex(inf, 0))/C(complex(1, 1)))

	// Near misses.
	fmt.Println("near:", complex(1, 2)/complex(3, 4), complex64(complex(1, 2))/complex64(complex(3, 4)), complex(5, -7)/complex(-2, 0.5),
		complex(1, 1)/complex(1, 1), complex(2, 0)/complex(0, 2))
}
