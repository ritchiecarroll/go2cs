// A second package that calls through the first one's generics and embeds its generic types.
package mid

import "wf1/lib"

type More interface {
	lib.Both
	Name() string
}

func Through[S lib.Both](s ...S) *lib.Holder[S]  { return lib.Hold(s...) }
func Through2[S More](s ...S) *lib.Holder[S]     { return Through(s...) }
func SameT[S lib.Labeler](s ...S) *lib.Holder[S] { return lib.Same(s...) }
func Pairs[S More](a, b S) lib.Pair[S, S]        { return lib.MakePair(a, b) }

type Box[S lib.Both] struct {
	H *lib.Holder[S]
	Z lib.Sized[S]
}

func NewBox[S lib.Both](s S) Box[S] { return Box[S]{lib.Hold(s), lib.Size1(s)} }

type TagBox struct{ lib.Holder[lib.Tag] }

type Emb[S More] struct{ *lib.Holder[S] }

func NewEmb[S More](s ...S) Emb[S] { return Emb[S]{Through2(s...)} }

func (b Box[S]) Both() string { return b.H.Text() + lib.Show(b.H) }

type narrow interface{ Label() string }

type pile[S narrow] struct{ s []S }

func Total[S lib.Both](s ...S) string {
	p := &pile[S]{s}
	t := "mid:"
	for _, v := range p.s {
		t += v.Label()
	}
	return t + lib.Total(s...)
}
