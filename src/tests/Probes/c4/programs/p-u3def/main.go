package main

import "u3def/lib"

type h struct{ *lib.PtrIn }

func main() { x := h{lib.New()}; defer x.Inc() }
