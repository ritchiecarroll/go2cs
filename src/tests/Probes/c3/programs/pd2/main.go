package main

type namer interface{ name() string }

type leaf struct{ s string }

func (l *leaf) name() string { return l.s }

type mid struct{ leaf }

type top struct {
	*leaf
	mid
}

type outer struct{ *top }

func main() {
	o := &outer{&top{&leaf{"near"}, mid{leaf{"far"}}}}
	println(o.name(), namer(o).name())
}
