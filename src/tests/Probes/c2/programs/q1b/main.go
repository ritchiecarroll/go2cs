package main

import (
	"fmt"
	"sync"

	"example/q1b/lib"
)

type mod struct{ s string }

func (m *mod) String() string { return m.s }

func (m *mod) Provision(c lib.Ctx) error { m.s += fmt.Sprint(c.N); return nil }

var (
	mu     sync.Mutex
	pools  = map[string]map[int]interface{ Close() error }{}
	hooks  = map[string][]func(interface{ String() string }) error{}
	nested struct {
		m map[string]interface{ Destruct() error }
		c chan interface{ Close() error }
	}
	table = [...]struct {
		n string
		v interface{ String() string }
	}{{"a", &mod{"x"}}, {"b", nil}}
	inits = map[string]interface{ String() string }{"i": &mod{"init"}}
	ptrs  []*interface{ String() string }
)

type res struct{}

func (res) Close() error    { return fmt.Errorf("closed") }
func (res) Destruct() error { return nil }

func main() {
	lib.Add("m", &mod{"m"})
	fmt.Println((<-lib.Ch).Provision(lib.Ctx{N: 2}), lib.Reg["m"], lib.List[0].String())
	pools["p"] = map[int]interface{ Close() error }{1: res{}}
	fmt.Println(pools["p"][1].Close(), pools["q"][1] == nil)
	hooks["h"] = append(hooks["h"], func(v interface{ String() string }) error { return fmt.Errorf("h %s", v) })
	fmt.Println(hooks["h"][0](inits["i"]))
	nested.m = map[string]interface{ Destruct() error }{"r": res{}}
	nested.c = make(chan interface{ Close() error }, 1)
	nested.c <- res{}
	for k, v := range nested.m {
		if c, ok := v.(interface{ Close() error }); ok {
			fmt.Println(k, c.Close(), (<-nested.c).Close(), v.Destruct())
		}
	}
	for _, t := range table {
		fmt.Println(t.n, t.v)
	}
	v := inits["i"]
	ptrs = append(ptrs, &v)
	fmt.Println((*ptrs[0]).String(), len(inits))
	delete(inits, "i")
	fmt.Println(len(inits))
}
