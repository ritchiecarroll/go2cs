package lib

import "errors"

// LongSealer is a method-set interface another package wraps in its own.
type LongSealer interface {
	Overhead() int
}

// ShortSealer embeds LongSealer and adds a method.
type ShortSealer interface {
	LongSealer
	KeyPhase() bool
}

type aead struct{ n int }

func (a *aead) Overhead() int  { return a.n }
func (a *aead) KeyPhase() bool { return a.n%2 == 0 }

// ErrNoKeys is returned beside a nil sealer.
var ErrNoKeys = errors.New("no keys")

// Initial returns a LongSealer beside an error.
func Initial() (LongSealer, error) { return &aead{1}, nil }

// Short returns a ShortSealer beside an error.
func Short() (ShortSealer, error) { return &aead{2}, nil }

// None returns a nil LongSealer beside an error.
func None() (LongSealer, error) { return nil, ErrNoKeys }

// Two returns two LongSealers.
func Two() (LongSealer, LongSealer) { return &aead{3}, &aead{4} }
