package main

import "fmt"

type readings []float64

func main() {
	var r readings
	r = append(r, (1<<20)*(1<<20)/(1<<30))
	fmt.Println(1, r[len(r)-1])
	r = append(r, 'a'*'a'*'a'*'a'*'a'/'a')
	fmt.Println(2, r[len(r)-1])
	r = append(r, 7%4*(1<<30)*4/8)
	fmt.Println(3, r[len(r)-1])
	r = append(r, (1<<40)/3%7)
	fmt.Println(4, r[len(r)-1])
	r = append(r, (1<<62)/3)
	fmt.Println(5, r[len(r)-1])
	r = append(r, 1<<31-1)
	fmt.Println(6, r[len(r)-1])
	r = append(r, 1<<31/2)
	fmt.Println(7, r[len(r)-1])
	r = append(r, -(1<<31))
	fmt.Println(8, r[len(r)-1])
	r = append(r, (1<<31)>>1)
	fmt.Println(9, r[len(r)-1])
	r = append(r, 1<<30*2)
	fmt.Println(10, r[len(r)-1])
	r = append(r, 2147483647/2+2147483647/2+2)
	fmt.Println(11, r[len(r)-1])
	r = append(r, 'a'<<24)
	fmt.Println(12, r[len(r)-1])
	r = append(r, 'a'<<25)
	fmt.Println(13, r[len(r)-1])
	r = append(r, 0x7fffffff%10*1000000000)
	fmt.Println(14, r[len(r)-1])
	r = append(r, 5/2*0x7fffffff)
	fmt.Println(15, r[len(r)-1])
	r = append(r, 7/2*(1<<31))
	fmt.Println(16, r[len(r)-1])
	r = append(r, (7/2)<<31)
	fmt.Println(17, r[len(r)-1])
	r = append(r, 1<<31|1)
	fmt.Println(18, r[len(r)-1])
	r = append(r, (1<<33)%5*(1<<33)%7)
	fmt.Println(19, r[len(r)-1])
}
