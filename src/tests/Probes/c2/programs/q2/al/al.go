package al

import "example/q2/lib"

type Runner = lib.Doer

func Take(r Runner) string { return "t" + r.Do() }
