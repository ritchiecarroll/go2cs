package only

import "P3QBb/in/P3QBb/user"

func Peek(b user.Both, nb user.NearBoth) []string {
	x := b.Near
	y := b.Box
	z := nb.Root
	w := nb.Box
	t := user.Table
	out := []string{x.V.Who(), y.V.Who(), z.Get().Who(), w.Get().Who()}
	for k, v := range t {
		out = append(out, k.Who(), v.Who())
	}
	r := user.R{}
	e := user.E{}
	it, jt := r.Item, e.Item
	return append(out, it.Who(), jt.Who())
}
