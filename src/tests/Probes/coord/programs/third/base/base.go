// Package base embeds interfaces in fields that another package cannot name.
package base

import (
	"errors"
	"fmt"
)

type B struct{ error }

func NewB(s string) B { return B{errors.New(s)} }

type namer = fmt.Stringer

type N struct{ namer }

type tag struct{ s string }

func (t tag) String() string { return "tag " + t.s }

func NewN(s string) N { return N{tag{s}} }

type Shown struct{ fmt.Stringer }

func NewShown(s string) Shown { return Shown{tag{s}} }

type Deep struct{ B }

type hidden interface{ Secret() string }

type H struct{ hidden }

func (t tag) Secret() string { return "secret " + t.s }

func NewH(s string) H { return H{tag{s}} }
