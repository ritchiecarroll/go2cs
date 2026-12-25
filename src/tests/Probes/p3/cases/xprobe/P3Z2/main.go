// Review probe: a witnessed type parameter standing for each kind of type, handed to another package's generics.
package main

import (
	"fmt"

	"go2cs/P3Z2/mid"
)

type own int16

func (o own) String() string { return fmt.Sprint("own", int(o)) }

type wrap struct {
	own
	n int
}

type sl []int

func (s sl) String() string { return fmt.Sprint("sl", len(s)) }

type mp map[string]int

func (m mp) String() string { return fmt.Sprint("mp", len(m)) }

type fn func() string

func (f fn) String() string { return "fn" + f() }

type arr [2]int

func (a arr) String() string { return fmt.Sprint("arr", a[0], a[1]) }

type str string

func (s str) String() string { return "str" + string(s) }

type fl float64

func (f fl) String() string { return fmt.Sprint("fl", float64(f)) }

type ch chan int

func (c ch) String() string { return fmt.Sprint("ch", cap(c)) }

type pt struct{ x int }

func (p *pt) String() string { return fmt.Sprint("pt", p.x) }

type any2 interface {
	fmt.Stringer
	Mark()
}

type marked struct{ v int }

func (m marked) String() string { return fmt.Sprint("marked", m.v) }
func (m marked) Mark()          {}

func main() {
	fmt.Println("01", mid.Report(own(1)), mid.Report(wrap{own: 2, n: 3}), mid.Report(&wrap{own: 4}))
	fmt.Println("02", mid.Report(sl{1, 2}), mid.Report(mp{"a": 1}), mid.Report(fn(func() string { return "x" })))
	fmt.Println("03", mid.Report(arr{3, 4}), mid.Report(str("s")), mid.Report(fl(1.5)), mid.Report(ch(make(chan int, 3))))
	fmt.Println("04", mid.Report(any2(marked{5})), mid.Report(marked{6}), mid.Report(&marked{7}))
	a := mid.Echo(arr{8, 9})
	a[0] = 1
	s := mid.Echo(sl{8, 9})
	s[0] = 1
	fmt.Println("05", a, s, len(mid.Echo(mp{"k": 2})), mid.Echo(fn(func() string { return "y" }))(), mid.Echo(str("t"))+"u", mid.Echo(fl(2))*2)
	fmt.Println("06", mid.Echo(wrap{own: 3, n: 4}).n, mid.Echo(&wrap{own: 3, n: 5}).n, cap(mid.Echo(ch(make(chan int, 2)))))
	fmt.Println("07", mid.Own(own(7)), mid.Own(&pt{7}), mid.Own(arr{7, 7}), mid.Own(str("seven")))
	fmt.Println("09", mid.Both(own(9), &pt{9}), mid.Both(sl{1}, arr{1, 2}), mid.Both(fmt.Stringer(own(1)), any2(marked{2})))
}
