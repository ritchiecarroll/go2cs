package main

import (
	"fmt"
	"net/netip"
	"time"
)

type namer interface{ String() string }

func show[S fmt.Stringer](s S) string { return s.String() }

func local[S namer](s S) string { return s.String() }

func main() {
	fmt.Println(show(time.Second), local(time.Second))
	fmt.Println(show(time.Monday), local(time.Monday))
	fmt.Println(show(netip.IPv4Unspecified()), local(netip.IPv4Unspecified()))
}
