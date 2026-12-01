package lib

import "go2cs/probe/b/util"

type W2 struct {
	util.Rec
	K util.Kind
}

type F2 func(util.Kind) util.Kind

type A2 = util.Kind

type M2 util.Kind

func (b Flags) Do2(k util.Kind) util.Kind              { return k.Negate() + util.Kind(b) }
func (b Flags) Many2(ks ...util.Kind) []util.Kind      { return ks }
func (b Flags) Map2(m map[util.Kind]*util.Rec) Box[util.Kind] {
	var out Box[util.Kind]
	for k := range m {
		out.V = k
	}
	return out
}
func (b Flags) Fn2(f func(util.Kind) util.Kind) F2    { return f }
func (b Flags) Anon2(s struct{ K util.Kind }) util.Kind { return s.K }
func (b Flags) Get2(i interface{ Twin() util.Kind }) util.Kind { return i.Twin() }
func (b Flags) Arr2(a [2]util.Kind, c chan util.Kind) (util.Kind, *util.Rec) { return a[1], nil }

func Show2(k util.Kind) string { var s Shower = k; return s.Show() }
func Named2(r util.Rec) string { var n Namer = r; return n.Name() }
func Ptr2(r *util.Rec) int     { var p Bumper = r; p.Bump(); return r.N }
func Any2(k util.Kind) any     { return k }
func Conv2(f Flags) M2        { return M2(util.Kind(f)) }
func Wrap2() W2               { w := W2{K: 4}; w.Bump(); return w }
