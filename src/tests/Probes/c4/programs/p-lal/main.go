package main

import "fmt"

func a() any {
	type C = int8
	v := struct{ C }{100}
	v.C += 100
	return v
}
func b() any {
	type C = uint8
	v := struct{ C }{100}
	v.C += 100
	return v
}
func c() any {
	type E = float64
	v := struct{ F E }{7}
	v.F /= 2
	return v
}
func d() any {
	type E = int
	v := struct{ F E }{7}
	v.F /= 2
	return v
}
func e() any {
	type E = int8
	v := []struct{ F E }{{100}}
	v[0].F += 100
	return v
}
func f() any {
	type E = uint8
	v := []struct{ F E }{{100}}
	v[0].F += 100
	return v
}

func main() {
	fmt.Println(a(), b(), c(), d(), e(), f())
	fmt.Printf("%T %T %T %T\n", a(), b(), c(), d())
	fmt.Println(a() == b(), c() == d())
}
