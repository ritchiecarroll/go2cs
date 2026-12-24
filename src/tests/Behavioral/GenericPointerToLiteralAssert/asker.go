package main

func askEarlier[T any](a any) int {
	if p, ok := a.(*struct{ Items []T }); ok {
		p.Items = p.Items[1:]
		return len(p.Items)
	}
	return -1
}
