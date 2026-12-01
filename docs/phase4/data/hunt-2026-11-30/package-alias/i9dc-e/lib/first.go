package lib

import "go2cs/probe/a/util"

type W1 struct {
	util.Rec
	K util.Kind
}

type F1 func(util.Kind) util.Kind

type A1 = util.Kind

type M1 util.Kind

func (b Flags) Do1(k util.Kind) util.Kind              { return k.Twice() + util.Kind(b) }
func (b Flags) Many1(ks ...util.Kind) []util.Kind      { return ks }
func (b Flags) Map1(m map[util.Kind]*util.Rec) Box[util.Kind] {
	var out Box[util.Kind]
	for k := range m {
		out.V = k
	}
	return out
}
func (b Flags) Fn1(f func(util.Kind) util.Kind) F1    { return f }
func (b Flags) Anon1(s struct{ K util.Kind }) util.Kind { return s.K }
func (b Flags) Get1(i interface{ Twin() util.Kind }) util.Kind { return i.Twin() }
func (b Flags) Arr1(a [2]util.Kind, c chan util.Kind) (util.Kind, *util.Rec) { return a[1], nil }

func Show1(k util.Kind) string { var s Shower = k; return s.Show() }
func Named1(r util.Rec) string { var n Namer = r; return n.Name() }
func Ptr1(r *util.Rec) int     { var p Bumper = r; p.Bump(); return r.N }
func Any1(k util.Kind) any     { return k }
func Conv1(f Flags) M1        { return M1(util.Kind(f)) }
func Wrap1() W1               { w := W1{K: 4}; w.Bump(); return w }
