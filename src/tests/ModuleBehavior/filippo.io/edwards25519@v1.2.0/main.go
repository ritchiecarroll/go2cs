// The sample program for filippo.io/edwards25519 v1.2.0: an Ed25519 public key made by hand, and the group law on small scalars.
package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha512"
	"fmt"

	"filippo.io/edwards25519"
)

func small(n byte) *edwards25519.Scalar {
	b := make([]byte, 32)
	b[0] = n
	s, err := edwards25519.NewScalar().SetCanonicalBytes(b)
	if err != nil {
		panic(err)
	}
	return s
}

func main() {
	seed := bytes.Repeat([]byte{7}, ed25519.SeedSize)
	h := sha512.Sum512(seed)
	s, err := edwards25519.NewScalar().SetBytesWithClamping(h[:32])
	pub := new(edwards25519.Point).ScalarBaseMult(s).Bytes()
	fmt.Printf("%x %v\n", pub, err)
	fmt.Println(bytes.Equal(pub, ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey)))

	two, three := new(edwards25519.Point).ScalarBaseMult(small(2)), new(edwards25519.Point).ScalarBaseMult(small(3))
	five := new(edwards25519.Point).ScalarBaseMult(small(5))
	fmt.Println(new(edwards25519.Point).Add(two, three).Equal(five), new(edwards25519.Point).Subtract(five, two).Equal(three))
	_, err = new(edwards25519.Point).SetBytes(bytes.Repeat([]byte{2}, 32))
	fmt.Println(err)
}
