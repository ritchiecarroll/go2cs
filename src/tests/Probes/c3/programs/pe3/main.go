package main

type namer interface{ name() string }

type leaf struct {
	s    string
	self *leaf
}

func (l *leaf) name() string { l.self = l; return l.s }

type mid struct{ leaf }

type top struct {
	*leaf
	mid
}

type outer struct{ *top }

func main() {
	o := &outer{&top{&leaf{s: "near"}, mid{leaf{s: "far"}}}}
	println(o.name(), namer(o).name(), namer(*o).name())
}
