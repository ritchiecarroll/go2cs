package main

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

type Address struct {
	Street, City string
	Zip          *int
}
type Level int

const (
	Low Level = iota
	High
)

func (l Level) String() string { return [...]string{"low", "high"}[l] }

type Person struct {
	Name    string
	Age     int
	Addr    Address
	Tags    []string
	Scores  map[string]float64
	Boss    *Person
	Lvl     Level
	private error
	Any     interface{}
	F       func()
	Since   time.Duration
	Raw     []byte
	Arr     [2]bool
	R       rune
}
type Animal interface{ Sound() string }
type Dog struct{ Name string }
type Cat struct {
	*Dog
	Lives int
}

func (d Dog) Sound() string  { return d.Name + " woof" }
func (c *Cat) Sound() string { return c.Name + " meow" }

type Celsius float64
type Pt struct{ X, Y int }

func (p Pt) String() string { return fmt.Sprintf("<%d,%d>", p.X, p.Y) }

type stock struct {
	Qty   int
	Price float64
}

func main() {
	p := Person{Name: "Ann", Age: 30, Addr: Address{"1 Main", "Oslo", nil}, Tags: []string{"a", "b c"},
		Scores: map[string]float64{"z": 1, "a": 2.5}, Lvl: High, Since: time.Second, Raw: []byte("hi"), R: 'x', Any: Pt{1, 2}}
	fmt.Printf("%v\n%+v\n", p, p)
	fmt.Printf("%#v\n", Address{"s", "c", nil})
	fmt.Printf("%#v %#v %#v %#v %#v\n", Pt{1, 2}, []string{"a"}, map[string]int{"b": 1, "a": 2}, Celsius(1.5), struct{ A any }{3})
	fmt.Printf("%T %T %T %T %T\n", p, &p, p.Tags, p.Scores, p.Any)
	fmt.Println(&Pt{3, 4}, []*Pt{}, []Pt{{1, 2}, {3, 4}}, map[Pt]string{{2, 1}: "b", {1, 1}: "a"}, &Address{City: "X"}, &[]int{1}, &map[string]int{"a": 1})
	animals := []Animal{Dog{"Rex"}, &Cat{&Dog{"Tom"}, 9}}
	for i, a := range animals {
		switch v := a.(type) {
		case Dog:
			fmt.Println(i, "dog", v.Name, a.Sound())
		case *Cat:
			fmt.Println(i, "cat", v.Lives, a.Sound(), v.Dog.Sound())
		}
	}
	inv := map[string]stock{"apple": {5, 0.5}, "pear": {2, 0.75}}
	s := inv["apple"]
	s.Qty += 10
	fmt.Println(inv["apple"], s)
	inv["apple"] = s
	ptrs := map[string]*stock{"kiwi": {1, 2}}
	ptrs["kiwi"].Qty++
	if v, ok := inv["none"]; !ok {
		fmt.Println("missing", v, ok, len(inv))
	}
	fmt.Println(inv, *ptrs["kiwi"])
	keys := make([]string, 0, len(inv))
	for k := range inv {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%-8s|%4d|%6.2f|%q\n", k, inv[k].Qty, inv[k].Price, k)
	}
	people := []Person{{Name: "Bob", Age: 25}, {Name: "Al", Age: 35}, {Name: "Cy", Age: 25}}
	sort.Slice(people, func(i, j int) bool {
		if people[i].Age != people[j].Age {
			return people[i].Age < people[j].Age
		}
		return people[i].Name > people[j].Name
	})
	for _, q := range people {
		fmt.Print(q.Name, " ", q.Age, "; ")
	}
	fmt.Println()
	groups := map[int][]string{}
	for _, q := range people {
		groups[q.Age] = append(groups[q.Age], q.Name)
	}
	nested := map[string]map[string]int{"x": {"y": 1}}
	nested["x"]["z"]++
	fmt.Println(groups, nested, nested["q"]["r"])
	var sb strings.Builder
	for i := 3; i > 0; i-- {
		fmt.Fprintf(&sb, "%d...", i)
	}
	sb.WriteString("go")
	sb.WriteByte('!')
	sb.WriteRune('é')
	fmt.Println(sb.String(), sb.Len(), strings.Repeat("=", 5), strings.Fields(" a  b "), strings.Split("a,b,c", ","))
	for i, r := range "héy" {
		fmt.Print(i, ":", string(r), " ")
	}
	fmt.Println(len("héy"), []rune("héy"), "héy"[1], strings.ToUpper("héy"), strings.Title("ab cd"))
	fmt.Printf("%5t|%x|%X|%08b|%o|%c|%U|%e|%p\n", true, "hi", 255, 5, 8, 'G', 'G', 1234.5, nil)
	fmt.Printf("%d %s %v %!|%z %d\n", "str", 5, nil, 1)
	fmt.Printf("%6.2f%%|%*d|%-5s|%+d|% d|%x\n", 12.345, 5, 42, "ab", 7, 7, []byte{1, 171})
	a := [3]int{1, 2, 3}
	b := a
	b[0] = 9
	sl := a[:2]
	sl = append(sl, 7)
	fmt.Println(a, b, sl, len(sl), cap(sl), a == b)
	x := p
	x.Tags[0] = "shared"
	x.Addr.City = "Rome"
	fmt.Println(p.Tags, p.Addr.City, x.Addr.City)
	_, err := os.Open("/no/such/file")
	fmt.Println(err, errors.Is(err, os.ErrNotExist))
	var np *Person
	defer func() {
		r := recover()
		fmt.Println("recovered:", r)
		var idx []int
		defer func() { fmt.Println(recover()) }()
		fmt.Println(idx[len(a)])
	}()
	fmt.Println(np.Name)
}
