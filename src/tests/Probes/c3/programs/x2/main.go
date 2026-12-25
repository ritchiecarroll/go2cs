package main

import (
	"fmt"
	"reflect"
)

type T struct{ a [2]int }
type E struct{ A [2]int }

func main() {
	v := reflect.ValueOf
	{
		src, dst := []T{{[2]int{1, 2}}}, make([]T, 1)
		reflect.Copy(v(dst), v(src))
		src[0].a[0] = 9
		fmt.Println("01", dst, src)
	}
	{
		src := [][2]int{{1, 2}}
		r := reflect.AppendSlice(v([][2]int{}), v(src)).Interface().([][2]int)
		src[0][0] = 9
		fmt.Println("02", r, src)
	}
	{
		src := [][2]int{{1, 2}, {3, 4}}
		sv := v(src)
		sv.Index(0).Set(sv.Index(1))
		src[1][0] = 9
		fmt.Println("03", src)
	}
	{
		src := [][2]int{{1, 2}}
		m := map[string][2]int{}
		v(m).SetMapIndex(v("a"), v(src).Index(0))
		src[0][0] = 9
		fmt.Println("04", m, src)
	}
	{
		src := [][2]int{{1, 2}}
		c := make(chan [2]int, 1)
		v(c).Send(v(src).Index(0))
		src[0][0] = 9
		fmt.Println("05", <-c, src)
	}
	{
		src := [][2]int{{1, 2}}
		x := v(src).Index(0).Interface()
		src[0][0] = 9
		fmt.Println("06", x, src)
	}
	{
		src := [][2]int{{1, 2}}
		r := reflect.Append(v([][2]int{}), v(src).Index(0)).Interface()
		src[0][0] = 9
		fmt.Println("07", r, src)
	}
	{
		src := [][2]int{{1, 2}}
		f := func(a [2]int) { a[0] = 50 }
		v(f).Call([]reflect.Value{v(src).Index(0)})
		fmt.Println("08", src)
	}
	{
		a, b := E{[2]int{1, 2}}, E{}
		v(&b).Elem().Set(v(&a).Elem())
		a.A[0] = 9
		fmt.Println("09", a, b)
		v(&b).Elem().Field(0).Set(v(&a).Elem().Field(0))
		a.A[0] = 10
		fmt.Println("10", a, b)
	}
	{
		src := [2][2]int{{1, 2}, {3, 4}}
		dst := [2][2]int{}
		reflect.Copy(v(&dst).Elem(), v(src))
		reflect.Copy(v(dst[:1]), v(src[1:]))
		src[1][0] = 9
		fmt.Println("11", dst, src)
	}
	{
		src := [][2]int{{1, 2}, {3, 4}}
		reflect.Copy(v(src[1:]), v(src))
		src[0][0] = 9
		fmt.Println("12", src)
	}
	{
		src := [][]int{{1}}
		dst := make([][]int, 1)
		reflect.Copy(v(dst), v(src))
		src[0][0] = 9
		fmt.Println("13", dst)
	}
}
