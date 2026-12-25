package app

import "example.com/lockdl/lib"

type named interface{ Name() string }

func First() string {
	var x named = &lib.S{N: "abc"}
	return x.Name()
}
