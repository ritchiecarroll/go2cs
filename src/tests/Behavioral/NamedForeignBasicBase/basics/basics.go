package basics

import "strconv"

// Defined types over basic types, each with a method of its own (a type declared over one of these
// in ANOTHER package has none of them, which is Go's rule for a defined type).
type Digest string

func (d Digest) Algorithm() string { return string(d[:6]) }

type Ticks int64

func (t Ticks) String() string { return strconv.FormatInt(int64(t), 10) + " ticks" }

type Ratio float64

type Flag bool

// A chain: a defined type over another package-level defined type.
type Name Digest
