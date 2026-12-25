package main

type point struct{ N int }

func (p *point) Move(d int) { p.N += d }

type mid struct{ *point }

type outer struct{ *mid }

func value(o outer) {
	f := o.Move
	o.mid.point = &point{100}
	f(7)
}

func deferred(o outer) {
	defer o.Move(7)
	o.mid.point = &point{100}
}

func main() {
	keep := &point{5}
	a := outer{&mid{keep}}
	value(a)
	println(keep.N, a.N)
	keep2 := &point{5}
	b := outer{&mid{keep2}}
	deferred(b)
	println(keep2.N, b.N)
}
