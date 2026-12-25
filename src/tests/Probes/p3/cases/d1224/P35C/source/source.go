package source

type Source struct {
	N    int
	Next *Source
}

func Chain(ns ...int) *Source {
	var head *Source
	for i := len(ns) - 1; i >= 0; i-- {
		head = &Source{N: ns[i], Next: head}
	}
	return head
}
