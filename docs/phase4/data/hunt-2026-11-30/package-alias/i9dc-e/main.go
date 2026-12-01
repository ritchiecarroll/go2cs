package main

import (
	"fmt"

	first "go2cs/probe/a/util"
	second "go2cs/probe/b/util"
	"go2cs/probe/lib"
)

type t1 struct{}

func (t1) Twin() first.Kind { return 7 }

type t2 struct{}

func (t2) Twin() second.Kind { return 8 }

func main() {
	b := lib.Flags(3)
	fmt.Println(b.Do1(5), b.Do2(5), b.Many1(1, 2), b.Many2(1, 2))
	fmt.Println(b.Map1(map[first.Kind]*first.Rec{9: nil}), b.Map2(map[second.Kind]*second.Rec{9: nil}))
	fmt.Println(b.Fn1(first.Kind.Twice)(2), b.Fn2(second.Kind.Negate)(2))
	fmt.Println(b.Anon1(struct{ K first.Kind }{1}), b.Anon2(struct{ K second.Kind }{2}), b.Get1(t1{}), b.Get2(t2{}))
	fmt.Println(b.Arr1([2]first.Kind{1, 2}, nil))
	fmt.Println(b.Arr2([2]second.Kind{1, 2}, nil))
	fmt.Println(lib.Show1(1), lib.Show2(1), lib.Named1(first.Rec{}), lib.Named2(second.Rec{}))
	fmt.Println(lib.Ptr1(&first.Rec{}), lib.Ptr2(&second.Rec{}))
	fmt.Printf("%T %T %T %T\n", lib.Any1(1), lib.Any2(1), lib.Conv1(1), lib.Conv2(1))
	w1, w2 := lib.Wrap1(), lib.Wrap2()
	fmt.Println(w1.N, w2.N, w1.Name(), w2.Name(), w1.K, w2.K)
}
