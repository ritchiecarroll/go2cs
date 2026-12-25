package main

func main() {
	const (
		A    = iota
		iota = iota
		B
	)
	println(A, B)
}
