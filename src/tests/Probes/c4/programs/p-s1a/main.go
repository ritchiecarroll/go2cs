package main

import (
	"fmt"
	"net/netip"
	"time"
)

func F[T fmt.Stringer](x T) string { return x.String() }

type D time.Duration

func (d D) String() string { return time.Duration(d).String() }

type W struct{ time.Duration }

func main() { fmt.Println(F(D(5)), F(W{6}), F(fmt.Stringer(time.Duration(7)))); _ = netip.Addr{} }
