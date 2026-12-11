package aliaslib

// A DIFFERENT package that shares aliaslib's name and publishes an alias of the same name, R16, over its
// own struct. main imports this one, so its `aliaslibꓸR16` is the only R16 alias main has a name for.
type R16 = Mark

type Mark struct {
	Label string
}
