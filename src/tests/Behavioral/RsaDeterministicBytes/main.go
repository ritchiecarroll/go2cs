// RsaDeterministicBytes prints RSA results that depend on every word of the Montgomery product: PKCS #1 v1.5
// signatures, verification of them and of tampered copies, and decryption of a fixed message, for the modulus sizes
// that Go's bigmod treats apart (1536 and 2048 bits, halves of 1024, 1536 and 2048) and for one that it does not.
// The keys are made from hashes of labels, so nothing here is random.
package main

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"fmt"
	"math/big"
)

// prime is the number that the hashes of a label spell, with its top two bits and its lowest set, plus an offset
// that was looked for beforehand and makes it a prime.
func prime(label string, bits int, offset int64) *big.Int {
	var b []byte
	for i := 0; len(b)*8 < bits; i++ {
		s := sha256.Sum256([]byte(fmt.Sprintf("go2cs %s %d %d", label, bits, i)))
		b = append(b, s[:]...)
	}
	b = b[:bits/8]
	b[0] |= 0xc0
	b[len(b)-1] |= 1
	p := new(big.Int).SetBytes(b)
	return p.Add(p, big.NewInt(offset))
}

func key(bits int, pOffset, qOffset int64) *rsa.PrivateKey {
	p, q := prime("p", bits/2, pOffset), prime("q", bits/2, qOffset)
	one := big.NewInt(1)
	phi := new(big.Int).Mul(new(big.Int).Sub(p, one), new(big.Int).Sub(q, one))
	k := &rsa.PrivateKey{
		PublicKey: rsa.PublicKey{N: new(big.Int).Mul(p, q), E: 65537},
		D:         new(big.Int).ModInverse(big.NewInt(65537), phi),
		Primes:    []*big.Int{p, q},
	}
	k.Precompute()
	if err := k.Validate(); err != nil {
		panic(err)
	}
	return k
}

func main() {
	for _, k := range []*rsa.PrivateKey{key(1024, 766, 436), key(2048, 1132, 1570), key(3072, 178, 358), key(4096, 454, 712)} {
		size := k.N.BitLen()
		n := sha256.Sum256(k.N.Bytes())
		fmt.Printf("%d modulus %x\n", size, n[:8])

		for i := 0; i < 2; i++ {
			h := sha256.Sum256([]byte(fmt.Sprintf("message %d", i)))
			sig, err := rsa.SignPKCS1v15(nil, k, crypto.SHA256, h[:])
			if err != nil {
				panic(err)
			}
			s := sha256.Sum256(sig)
			fmt.Printf("%d signature %d %x ... %x, sha256 %x\n", size, i, sig[:8], sig[len(sig)-8:], s[:8])
			fmt.Println(size, "verify", rsa.VerifyPKCS1v15(&k.PublicKey, crypto.SHA256, h[:], sig))
			sig[len(sig)/2] ^= 1
			fmt.Println(size, "verify tampered", rsa.VerifyPKCS1v15(&k.PublicKey, crypto.SHA256, h[:], sig))
		}

		// A padded message encrypted by hand, so that its padding is not random.
		em := make([]byte, k.Size())
		em[1] = 2
		text := "attack at dawn"
		for i := 2; i < len(em)-len(text)-1; i++ {
			em[i] = byte(i%255 + 1)
		}
		copy(em[len(em)-len(text):], text)
		c := new(big.Int).Exp(new(big.Int).SetBytes(em), big.NewInt(65537), k.N)
		plain, err := rsa.DecryptPKCS1v15(nil, k, c.FillBytes(make([]byte, k.Size())))
		fmt.Printf("%d decrypt %q %v\n", size, plain, err)
	}
}
