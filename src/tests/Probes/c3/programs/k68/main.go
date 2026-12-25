package main

type I interface{ Foo() }
type X struct{}

func main() {
	defer func() {
		r := recover()
		println(r.(error).Error())
	}()
	var i any = X{}
	_ = i.(I)
}
