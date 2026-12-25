package main

import "fmt"

const C = 3.0 / 1e3 * 1e3

func f() uintptr { return C }
func g() uint8   { return C }
func h() int     { return C }

func main() { fmt.Println(f(), g(), h()) }
