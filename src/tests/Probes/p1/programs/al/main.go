package main

type cell[T any] struct{ V T }

type slot[T any] struct{ V T }

func refill[T any](c cell[T]) (slot[T], *cell[T]) {
	s := slot[T](c)
	return s, &c
}

func main() {
	s, e := refill(cell[[2]int]{V: [2]int{1, 2}})
	e.V[0] = 9
	println(s.V[0], e.V[0])
}
