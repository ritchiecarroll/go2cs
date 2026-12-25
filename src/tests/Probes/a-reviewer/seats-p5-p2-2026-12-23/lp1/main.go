// A for clause that takes its variable's address: a pointer method in the condition or the post, &v, &v.f, an array sliced.
// One line a loop; Go gives every iteration its own copy of the variable.
package main

import "fmt"

type iter struct {
	i, n int
	arr  [3]int
}

func (it *iter) next() bool { it.i++; return it.i <= it.n }
func (it *iter) step()      { it.i += 2 }
func (it iter) done() bool  { return it.i >= it.n }

func walk(n int) iter { return iter{n: n} }

func bump(p *int) bool { *p++; return *p < 4 }

func fill(s []int, v int) bool { s[0] = v; return v < 3 }

func main() {
	// 01 pointer method in the condition, nothing else
	{
		sum := 0
		for it := walk(3); it.next(); {
			sum += it.i
		}
		fmt.Println("01", sum)
	}
	// 02 the same, and the body keeps the variable's address
	{
		var ps []*iter
		for it := walk(3); it.next(); {
			ps = append(ps, &it)
		}
		fmt.Println("02", ps[0].i, ps[1].i, ps[2].i, ps[0] != ps[1])
	}
	// 03 the same, and the body keeps a closure
	{
		var fs []func() int
		for it := walk(3); it.next(); {
			fs = append(fs, func() int { return it.i * 10 })
		}
		fmt.Println("03", fs[0](), fs[1](), fs[2]())
	}
	// 04 pointer method in the post
	{
		var fs []func() int
		for it := walk(7); !it.done(); it.step() {
			fs = append(fs, func() int { return it.i })
		}
		fmt.Println("04", len(fs), fs[0](), fs[1](), fs[3]())
	}
	// 05 pointer methods in both, and the body writes the variable
	{
		var ps []*iter
		for it := walk(9); it.next(); it.step() {
			it.n--
			ps = append(ps, &it)
		}
		fmt.Println("05", len(ps), ps[0].i, ps[0].n, ps[1].i, ps[1].n)
	}
	// 06 &v in the condition
	{
		var ps []*int
		for i := 0; bump(&i); {
			ps = append(ps, &i)
		}
		fmt.Println("06", len(ps), *ps[0], *ps[1], *ps[2])
	}
	// 07 &v.f in the post
	{
		var fs []func() int
		for it := walk(4); it.i < 3; bump(&it.i) {
			fs = append(fs, func() int { return it.i })
		}
		fmt.Println("07", len(fs), fs[0](), fs[1](), fs[2]())
	}
	// 08 an array in the variable, sliced in the condition
	{
		var ps []*iter
		for it, k := walk(0), 0; fill(it.arr[:], k); k++ {
			ps = append(ps, &it)
		}
		fmt.Println("08", len(ps), ps[0].arr, ps[2].arr)
	}
	// 09 continue and break with the condition's pointer method
	{
		var ps []*iter
		for it := walk(9); it.next(); {
			if it.i%2 == 0 {
				continue
			}
			if it.i > 6 {
				break
			}
			ps = append(ps, &it)
		}
		fmt.Println("09", len(ps), ps[0].i, ps[1].i, ps[2].i)
	}
	// 10 nested, the inner loop's condition takes the outer variable's address
	{
		var fs []func() int
		for it := walk(2); it.next(); {
			for j := 0; j < 2 && it.next(); j++ {
				fs = append(fs, func() int { return it.i*10 + j })
			}
			it.n++
		}
		fmt.Println("10", len(fs), fs[0](), fs[len(fs)-1]())
	}
	// 11 a labeled continue from an inner loop
	{
		var ps []*iter
	outer:
		for it := walk(5); it.next(); it.step() {
			for j := 0; j < 3; j++ {
				if j == 1 {
					continue outer
				}
				ps = append(ps, &it)
			}
		}
		fmt.Println("11", len(ps), ps[0].i, ps[1].i)
	}
	// 12 the pointer kept in one pass sees no later pass
	{
		var first *iter
		for it := walk(3); it.next(); {
			if first == nil {
				first = &it
			}
			first.n = 3
		}
		fmt.Println("12", first.i, first.n)
	}
	// 13 a goroutine in the body
	{
		ch := make(chan int, 3)
		for it := walk(3); it.next(); {
			go func() { ch <- it.i }()
		}
		a, b, c := <-ch, <-ch, <-ch
		fmt.Println("13", a+b+c, a*b*c)
	}
	// 14 a defer in the body
	func() {
		for it := walk(3); it.next(); {
			defer func() { fmt.Print(" ", it.i) }()
		}
		fmt.Print("14")
	}()
	fmt.Println()
	// 15 no body use at all, the post takes the address
	{
		n := 0
		for it := walk(6); !it.done(); it.step() {
			n++
		}
		fmt.Println("15", n)
	}
	// 16 a pointer variable (no address taken of the variable itself)
	{
		var ps []*iter
		for it := (&iter{n: 2}); it.next(); {
			ps = append(ps, it)
		}
		fmt.Println("16", len(ps), ps[0] == ps[1], ps[0].i)
	}
}
