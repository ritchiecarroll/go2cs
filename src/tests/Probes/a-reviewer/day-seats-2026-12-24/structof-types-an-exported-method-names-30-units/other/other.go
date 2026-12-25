// Package other is a third assembly: an unexported defined int, and an exported struct whose methods use it.
package other

type secret int

func (s secret) Twice() int { return int(s) * 2 }

type Carrier struct{ X int }

func (c Carrier) Sec() secret      { return secret(c.X) }
func (c Carrier) Add(s secret) int { return c.X + int(s) }

func Secret() any      { return secret(7) }
func SecretSlice() any { return []secret{1, 2} }
func SecretMap() any   { return map[secret]string{3: "c"} }
func SecretPtr() any   { s := secret(4); return &s }
func SecretFunc() any  { return func(s secret) secret { return s + 1 } }
