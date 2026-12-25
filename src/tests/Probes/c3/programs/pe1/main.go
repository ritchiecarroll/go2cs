package main

type namer interface{ name() string }

type leaf struct{ s string }

func (l *leaf) name() string { return l.s }

type mid struct{ leaf }

func (m *mid) other() {}

type top struct {
	*leaf
	mid
}

type side struct{ n int }

type outer struct {
	side
	*top
}

func main() {
	o := &outer{side{}, &top{&leaf{"near"}, mid{leaf{"far"}}}}
	println(o.name(), namer(o).name())
}
