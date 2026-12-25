package main

type node struct {
	parent *node
	v      int
}

func (n *node) depth() int { return 1 }

func a(path *node) int { p := path; p = p.parent; return path.depth() + p.v }
func b(path *node) int { k, p := 0, path; p = p.parent; return path.depth() + p.v + k }
func c(path *node) int { var k, p = 0, path; p = p.parent; return path.depth() + p.v + k }
func d(path *node) int {
	for p := path; p != nil; p = p.parent {
		return path.depth()
	}
	return 0
}
func e(path *node) int {
	for k, p := 0, path; p != nil; p = p.parent {
		return path.depth() + k
	}
	return 0
}
func f(path *node) int { var p *node; var k int; k, p = 0, path; p = p.parent; return path.depth() + k }

func main() {}
