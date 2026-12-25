package main

import "fmt"

func local2() {
	var x any = struct{ In []struct{ F6 int } }{[]struct{ F6 int }{{1}}}
	fmt.Println("local2", x.(struct{ In []struct{ F6 int } }).In[0].F6)
}

func local3() {
	var x any = struct{ P *struct{ F5 int } }{&struct{ F5 int }{5}}
	fmt.Println("local3", x.(struct{ P *struct{ F5 int } }).P.F5)
}
