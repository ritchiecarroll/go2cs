package main

import (
	"errors"
	"fmt"
	"unsafe"
)

type pair struct {
	a int32
	b int64
}

func recovered() (r any) {
	defer func() { r = (recover)() }()
	(panic)(errors.New("boom"))
}

func main() {
	s := (make)([]int, 2, 8)
	s = (append)(s, 3)
	fmt.Println((len)(s), (cap)(s))
	d := (make)([]int, 3)
	fmt.Println((copy)(d, s))
	m := (make)(map[string]int)
	m["k"] = 1
	(delete)(m, "k")
	fmt.Println((len)(m))
	p := (new)(int)
	*p = 7
	fmt.Println(*p)
	c := (complex)(1.5, 2.5)
	fmt.Println((real)(c), (imag)(c))
	fmt.Println((min)(3, 1, 2), (max)(3, 1, 2))
	ch := (make)(chan int, 1)
	ch <- 1
	(close)(ch)
	fmt.Println(<-ch)
	(clear)(m)
	(print)("")
	(println)()
	fmt.Println((unsafe.Sizeof)(pair{}), (unsafe.Alignof)(pair{}.b), (unsafe.Offsetof)(pair{}.b))
	fmt.Println(recovered())
	fmt.Println((len)("abc"))
}
