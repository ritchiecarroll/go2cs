package main

import "fmt"

type readings []float64
type r32 []float32

const seven = 7

func main() {
	fmt.Println(1, append(readings{}, ^5))
	fmt.Println(2, append(readings{}, -5))
	fmt.Println(3, append(readings{}, +5))
	fmt.Println(4, append(readings{}, 3/2+1))
	fmt.Println(5, append(readings{}, (3/2)*2))
	fmt.Println(6, append(readings{}, 2*(3/2)))
	fmt.Println(7, append(readings{}, 1+7%4))
	fmt.Println(8, append(readings{}, 10-7/2))
	fmt.Println(9, append(readings{}, 1<<3+1))
	fmt.Println(10, append(readings{}, 1+1<<3))
	fmt.Println(11, append(readings{}, 'a'+1))
	fmt.Println(12, append(readings{}, 'a'*2))
	fmt.Println(13, append(readings{}, 2*'a'))
	fmt.Println(14, append(readings{}, 'a'/2))
	fmt.Println(15, append(readings{}, -'a'))
	fmt.Println(16, append(readings{}, -(1<<3)))
	fmt.Println(17, append(readings{}, ^(1<<3)))
	fmt.Println(18, append(readings{}, -5/2))
	fmt.Println(19, append(readings{}, 7/-2))
	fmt.Println(20, append(readings{}, -7%3))
	fmt.Println(21, append(readings{}, 6&^3))
	fmt.Println(22, append(readings{}, 6|1))
	fmt.Println(23, append(readings{}, 6^3))
	fmt.Println(24, append(readings{}, 1<<40))
	fmt.Println(25, append(readings{}, 1<<31))
	fmt.Println(26, append(readings{}, 1<<30))
	fmt.Println(27, append(readings{}, 1<<33>>3))
	fmt.Println(28, append(readings{}, 1<<33>>1))
	fmt.Println(29, append(readings{}, (1<<40)/3))
	fmt.Println(30, append(readings{}, (1<<34)%7))
	fmt.Println(31, append(readings{}, (1<<40)/(1<<38)))
	fmt.Println(32, append(readings{}, 7/2.0))
	fmt.Println(33, append(readings{}, 1/2*3.0))
	fmt.Println(34, append(readings{}, 7/2+0.5))
	fmt.Println(35, append(readings{}, seven/2))
	fmt.Println(36, append(readings{}, seven/2+1))
	fmt.Println(37, append(readings{}, 7/2, 0.5, 2, 'x'))
	fmt.Println(38, append(r32{}, 7/2))
	fmt.Println(39, append(r32{}, 16777217/1))
	fmt.Println(40, append(r32{}, 1<<3, 0.25))
	fmt.Println(41, append(readings{}, (7/2)), append(readings{}, ((1 << 3))))
	fmt.Println(42, append(readings{}, 100/3/2))
	fmt.Println(43, append(readings{}, 100/(3/2)))
	fmt.Println(44, append(readings{}, 1<<3<<2))
	fmt.Println(45, append(readings{}, 7%4*2))
	fmt.Println(46, append(readings{}, 'b'-'a'+7/2))
	fmt.Println(47, append([]float64{}, 7/2, 1<<3), append([]float64(nil), 1<<33>>3))

	var r readings
	r = append(r, 7/2)
	r = append(r, 1<<33>>3)
	r = append(r, 3/2+1, 'a'+1)
	fmt.Println(48, r)

	x := 1 << 33 >> 3
	var f float64 = 1 << 33 >> 3
	fmt.Println(49, x, f)
}
