// Package inner is the shape of cockroachdb/redact's interfaces package: interfaces declared as ALIASES of unnamed ones.
package inner

type Messager = interface {
	Message() string
}

type Pair = interface {
	Messager
	Set(s string) (old string)
}

// None is an alias of the empty interface.
type None = interface{}
