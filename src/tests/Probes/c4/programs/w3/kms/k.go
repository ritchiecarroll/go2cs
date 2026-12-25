package kms

import "example.com/w3/api"

type KeyManager = api.KeyManager
type K struct{}

func (K) Get() int     { return 1 }
func (K) Close() error { return nil }
func New() KeyManager  { return K{} }
