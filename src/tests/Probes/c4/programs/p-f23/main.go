package main

import "fmt"

type F func(int) int

func (f F) Clone() F              { return f }
func (f F) DynamicInvoke(i int) int { return f(i) + 1 }
func (f F) GetInvocationList() []int { return []int{f(1)} }
func (f F) Invoke(i int) int { return f(i) * 100 }

func main() {
	f := F(func(i int) int { return i * 2 })
	fmt.Println(f.Clone()(2), f.DynamicInvoke(2), f.GetInvocationList(), f.Invoke(3), f(3))
}
