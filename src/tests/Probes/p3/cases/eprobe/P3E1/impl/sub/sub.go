// Package sub sits in a namespace that impl's namespace encloses.
package sub

import "P3E1/impl"

type IP = impl.Plain

type Getter interface{ Get() int }
type Setter interface{ Set(int) }
type Valer interface{ Val() int }

type SP struct{ *IP }

type SV struct{ IP }

func Run() (int, int, int, int) {
	sp := SP{&IP{N: 1}}
	var s Setter = sp
	var g Getter = sp
	s.Set(21)
	sv := &SV{}
	var s2 Setter = sv
	var v2 Valer = *sv
	s2.Set(22)
	var v3 Valer = sv
	return g.Get(), v2.Val(), v3.Val(), sv.Get()
}
