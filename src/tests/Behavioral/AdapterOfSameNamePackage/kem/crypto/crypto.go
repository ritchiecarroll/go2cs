// Package crypto declares an interface that the standard library's crypto has too. crypto/mlkem converts its keys to
// the library's one.
package crypto

import "crypto/mlkem"

type Encapsulator interface {
	Bytes() []byte
	Encapsulate() (sharedKey, ciphertext []byte)
}

func New(k *mlkem.EncapsulationKey768) Encapsulator { return k }
