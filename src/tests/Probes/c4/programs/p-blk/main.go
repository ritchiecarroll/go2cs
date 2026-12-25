package main

import "fmt"

func main() {
	n := 200
	{
		type C = uint8
		v := struct{ F C }{C(n)}
		v.F += 100
		fmt.Println(v.F, v)
	}
	{
		type C = uint16
		v := struct{ F C }{C(n)}
		v.F += 100
		fmt.Println(v.F, v)
	}
	{
		type C = int8
		v := []struct{ F C }{{C(100)}}
		v[0].F += 100
		fmt.Println(v[0].F, v)
	}
	{
		type C = float32
		v := map[string]struct{ F C }{"a": {0.1}}
		fmt.Println(float64(v["a"].F))
	}
	{
		type C = float64
		v := map[string]struct{ F C }{"a": {0.1}}
		fmt.Println(float64(v["a"].F))
	}
}
