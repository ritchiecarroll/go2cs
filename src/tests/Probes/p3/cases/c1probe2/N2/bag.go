package main

func (g Bag[S, P]) Size() int { return 1 }

func (g *Bag[S, P]) Ptr() P { return P(&g.s) }

func (g Bag[S, P]) Via() string {
	var n Namer = P(&g.s)

	return "via " + n.Name()
}
