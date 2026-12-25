// Package third reaches lib's interface below an unexported embed of its own.
package third

import "pe2/lib"

type inner struct{ lib.I }

type Outer struct{ inner }

func NewOuter(s string) Outer { return Outer{inner{lib.New(s)}} }

type WithOwn struct{ inner }

func (WithOwn) m() string { return "third.m" }

func NewWithOwn(s string) WithOwn { return WithOwn{inner{lib.New(s)}} }

type thirdM interface{ m() string }

func AskThird(v any) string {
	if x, ok := v.(thirdM); ok {
		return "third:" + x.m()
	}
	return "-"
}
