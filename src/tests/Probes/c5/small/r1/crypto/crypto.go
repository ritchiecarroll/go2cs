package crypto

import "crypto/mlkem"

type Encapsulator interface {
	Bytes() []byte
	Encapsulate() (sharedKey, ciphertext []byte)
}

func NewEncapsulator(k *mlkem.EncapsulationKey768) Encapsulator { return k }
