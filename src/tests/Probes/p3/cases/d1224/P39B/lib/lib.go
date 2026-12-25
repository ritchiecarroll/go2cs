// A package type and a type parameter of one name: the unnamed struct over the package type is not the one over the parameter.
package lib

type t int

type u struct{ n int }

var store struct{ Q t }

var held struct{ P u }

func Set(n int) { store.Q, held.P = t(n), u{n * 2} }

func Get() int { return int(store.Q) + held.P.n }

func Hold[t any](v t) *struct{ Q t } { return &struct{ Q t }{v} }

func Keep[u any](v u) struct{ P u } { return struct{ P u }{v} }
