package extension

type T struct{ V int }

type A = map[string]T

type B = []T

type F = func(T) int

type E = struct{ X int }

type P = *T

type G[X any] struct{ X X }

type GI = G[int]

const Max = 9

var Zero A
