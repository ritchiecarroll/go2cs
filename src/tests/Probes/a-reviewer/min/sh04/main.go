// Named results named like builtins, and a parameter named like an imported package.
package main

import "fmt"

func results() (len int, cap string, err error, nil bool) {
	len = 5
	cap = "c"
	nil = true
	return
}

func more() (new, make, true int, string float64) {
	new = 1
	make = new + 1
	defer func() { true = make * 10 }()
	string = 2.5
	return new, make, 0, string
}

func pkgName(fmt string) string { return fmt + "!" }

func main() {
	fmt.Println(results())
	fmt.Println(more())
	fmt.Println(pkgName("x"))
}
