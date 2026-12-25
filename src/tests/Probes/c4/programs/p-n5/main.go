package main

import "fmt"

type (
	Task      struct{ N int }
	List      []int
	Console   struct{}
	Object    map[string]any
	Type      int
	Attribute struct{ K, V string }
	Math      struct{}
	Span      struct{ Lo, Hi int }
	Convert   func(int) string
	Random    struct{}
	Tuple     struct{ A, B int }
	Array     [3]int
	Enum      int
	Delegate  struct{}
	Nullable  struct{ V *int }
	Buffer    struct{ b []byte }
	Index     int
	Range     struct{ From, To int }
	Version   string
	Environment map[string]string
	Activator struct{}
	Int32     int32
	Boolean   bool
	Dictionary map[string]int
	Memory    struct{}
	GC        struct{}
	Thread    struct{}
	Program   struct{}
	EventArgs struct{}
	Lazy      struct{}
	Guid      [16]byte
	Unsafe    struct{}
	String    string
	Char      byte
	Double    float64
	Byte      byte
)

func (t Type) String() string { return "T" }
func (Console) WriteLine()    { fmt.Println("wl") }

func main() {
	defer func() { fmt.Println(recover()) }()
	fmt.Println(Task{1}, List{1}, Console{}, Object{"a": 1}, Type(1), Attribute{"k", "v"}, Math{}, Span{1, 2}, Convert(func(i int) string { return "c" })(1), Random{}, Tuple{1, 2}, Array{1}, Enum(2), Delegate{}, Nullable{}, Buffer{}, Index(1), Range{1, 2}, Version("v"), Environment{}, Activator{}, Int32(5), Boolean(true), Dictionary{"a": 1}, Memory{}, GC{}, Thread{}, Program{}, EventArgs{}, Lazy{}, Guid{1}, Unsafe{}, String("s"), Char('c'), Double(1.5), Byte(1))
	Console{}.WriteLine()
	a := [3]int{1, 2, 3}
	b := a
	b[0] = 9
	var x any = b
	fmt.Println(a, x.([3]int), a[0:2])
	for i := range 2 {
		func() { fmt.Print(i) }()
	}
	s := []int{1}
	_ = s[len(a)]
}
