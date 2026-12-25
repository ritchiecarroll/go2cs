package mid

import "P3E6/impl"

// IP is this package's alias of another package's struct; MW and MV embed it.
type IP = impl.Plain

type MW struct{ *IP }

type MV struct{ IP }

func NewMW(n int) *MW { return &MW{&impl.Plain{N: n}} }

// NP has a NAMED pointer field spelled like the alias embed, and an interface embed that supplies Get.
type NP struct {
	IP *IP
	impl.GI
}

func NewNP(n, g int) *NP { return &NP{IP: &impl.Plain{N: n}, GI: &impl.Plain{N: g}} }
