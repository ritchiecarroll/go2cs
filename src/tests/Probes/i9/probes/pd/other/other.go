package other

import "fmt"

type List struct{ Items []int }
type Dictionary map[string]List
type IEnumerable interface{ Next() (int, bool) }
type KeyValuePair struct{ K, V string }
type HashSet map[int]struct{}
type Unsafe struct{ p *int }
type Thread func() int
type Interlocked int64
type Volatile struct{ v int }
type Stopwatch struct{ t int64 }
type Regex string
type Stream interface{ Read() int }
type File struct{ n string }
type Monitor struct{ List }
type MethodImpl struct{ a [2]int }
type GeneratedCode struct{ s string }
type BigInteger struct{ w []uint }
type Complex struct{ re, im float64 }
type Encoding int
type Linq struct{}
type Global struct{ x int }

func (t Thread) Start() int { return t() }
func (l *List) Add(i int)   { l.Items = append(l.Items, i) }
func (l List) Next() (int, bool) { return len(l.Items), len(l.Items) > 0 }

func Run() {
	var l List
	l.Add(3)
	var e IEnumerable = l
	fmt.Println(e.Next())
	fmt.Println(Dictionary{"a": l}, KeyValuePair{"k", "v"} == KeyValuePair{"k", "v"}, len(HashSet{1: {}}), Thread(func() int { return 2 }).Start())
	m := MethodImpl{[2]int{1, 2}}
	n := m
	n.a[0] = 5
	fmt.Println(m, n, m == n, Monitor{l}.Items, Complex{1, 2}, BigInteger{[]uint{1}}, map[Volatile]Interlocked{{1}: 2})
	fmt.Println(Unsafe{}.p == nil, Stopwatch{1}, Regex("r"), File{"f"}, Encoding(3), GeneratedCode{"g"}, Linq{}, Global{1})
}
