package main

import (
	"example.com/w3/api"
	"example.com/w3/kms"
	"fmt"
)

type manager struct {
	kms.KeyManager
	n int
}

func (m *manager) Get() int { return m.n }

func wrap(k kms.KeyManager) kms.KeyManager { return &manager{k, 3} }

func use(k api.KeyManager) int { return k.Get() }

var _ kms.KeyManager = (*manager)(nil)

func main() {
	m := &manager{kms.New(), 4}
	fmt.Println(wrap(m).Get(), use(m), m.Close())
}
