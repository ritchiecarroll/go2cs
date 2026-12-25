// Type parameters named nint and nuint, the names go2cs writes for int and uint.
package main

import "fmt"

func n[nint any](v nint) (nint, int) { return v, 1 }

func u[nuint any](v nuint, k uint) (nuint, uint) { return v, k + 1 }

func main() {
	fmt.Println(n("a"))
	fmt.Println(u(2.5, 3))
}
