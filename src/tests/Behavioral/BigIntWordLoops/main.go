// BigIntWordLoops runs big.Int's operations over numbers of 0 to 70 words, whose words are often all ones or zero,
// and prints a hash of the results for each size. Every sum, difference, shift, product and division goes through
// math/big's six word loops; the receiver is an operand half of the time, as z.Add(z, y) is in most programs.
package main

import (
	"crypto/sha256"
	"fmt"
	"hash"
	"math/big"
)

var state uint64 = 88172645463325252

func next() uint64 {
	state ^= state << 13
	state ^= state >> 7
	state ^= state << 17
	return state
}

func number(words int) *big.Int {
	b := make([]byte, words*8)
	for w := 0; w < words; w++ {
		v := next()
		switch next() % 5 {
		case 0:
			v = 0
		case 1:
			v = ^uint64(0)
		case 2:
			v = 1 << 63
		}
		for i := 0; i < 8; i++ {
			b[w*8+i] = byte(v >> (8 * i))
		}
	}
	x := new(big.Int).SetBytes(b)
	if next()%2 == 0 {
		x.Neg(x)
	}
	return x
}

func put(h hash.Hash, xs ...*big.Int) {
	for _, x := range xs {
		fmt.Fprintf(h, "%x;", x)
	}
}

func main() {
	for _, words := range []int{0, 1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17, 31, 32, 33, 39, 40, 41, 64, 70} {
		h := sha256.New()
		for round := 0; round < 12; round++ {
			x, y := number(words), number(words)
			if round%3 == 0 {
				y = number(words/2 + 1)
			}
			s := uint(next() % 200)
			put(h, new(big.Int).Add(x, y), new(big.Int).Sub(x, y), new(big.Int).Mul(x, y), new(big.Int).Mul(x, x))
			put(h, new(big.Int).Lsh(x, s), new(big.Int).Rsh(x, s))
			if y.Sign() != 0 {
				q, r := new(big.Int).QuoRem(new(big.Int).Mul(x, x), y, new(big.Int))
				d, m := new(big.Int).DivMod(x, y, new(big.Int))
				put(h, q, r, d, m)
				if words < 20 {
					put(h, new(big.Int).Exp(new(big.Int).Abs(x), big.NewInt(int64(next()%1000)), y))
				}
			}
			z := new(big.Int).Set(x)
			put(h, z.Add(z, y), z.Sub(y, z), z.Mul(z, y), z.Lsh(z, s), z.Rsh(z, s/2), z.Add(z, z), z.Sub(z, x), z.Mul(z, z))
		}
		fmt.Printf("%2d words %x\n", words, h.Sum(nil)[:12])
	}

	x := number(6)
	fmt.Println(x)
	fmt.Println(new(big.Int).Sub(x, x), new(big.Int).Lsh(x, 64), new(big.Int).Rsh(x, 300))
	f := big.NewInt(1)
	for i := int64(2); i <= 60; i++ {
		f.Mul(f, big.NewInt(i))
	}
	fmt.Println(f, f.BitLen(), new(big.Int).Sqrt(f))
}
