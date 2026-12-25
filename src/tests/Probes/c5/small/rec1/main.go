package main

func f(a []int, i int) {
	defer func() {
		switch recover().(type) {
		case string:
			println("string")
		case error:
			println("error")
		case nil:
			println("nil")
		default:
			println("other")
		}
	}()
	a[i]++
}

func g() {
	defer func() { println(recover() != nil) }()
	panic(nil)
}

func main() { f(make([]int, 1), 3); g() }
