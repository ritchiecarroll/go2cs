package main

type B struct{ error }
type S struct{ B }

func main() { println(S{}.B == B{}) }
