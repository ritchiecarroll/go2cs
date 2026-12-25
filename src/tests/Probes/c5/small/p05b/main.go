package main

import "fmt"

func main() {
	nil, true := 0, false
	string := "s"
	error := 3
	fmt.Println(nil, true, string, error)
	fmt.Println(nil+1, error)
	x := nil
	fmt.Println(x)
	int := 5
	fmt.Println(int)
	{
		byte, any, float64 := 1, 2, 3
		fmt.Println(byte, any, float64, byte+any)
	}
}
