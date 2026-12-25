package mid

import "example.com/ali/lib"

type Mine[S lib.Labeler] = lib.Holder[S]
type More interface {
	lib.Both
	Extra() bool
}

func Make[S More](x S) any            { return Mine[S]{V: x} }
func Make2[S lib.Both](x S) Mine[S]   { return Mine[S]{V: x} }
func Make3[S More](x S) *lib.Alias[S] { return lib.RetAlias(x) }
