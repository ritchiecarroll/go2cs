// Types declared in a function body with an exported name: the MarshalJSON idiom, in methods, generic code and literals.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

type Meta struct{ Kind string }

func (m Meta) Describe() string  { return "kind " + m.Kind }
func (m *Meta) SetKind(k string) { m.Kind = k }
func (m Meta) private() int      { return len(m.Kind) }

type Event struct {
	Meta
	ID   int
	When time.Duration
}

func (e Event) MarshalJSON() ([]byte, error) {
	type Alias Event
	return json.Marshal(struct {
		Alias
		When string
	}{Alias(e), e.When.String()})
}

func (e *Event) UnmarshalJSON(data []byte) error {
	type Alias Event
	aux := struct {
		*Alias
		When string
	}{Alias: (*Alias)(e)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	d, err := time.ParseDuration(aux.When)
	e.When = d
	return err
}

type Stamp struct {
	time.Time
	Zone string
}

func (s Stamp) Text() string {
	type Plain Stamp
	p := Plain(s)
	return fmt.Sprint(p.Year(), " ", p.Zone, " ", p.Time.Equal(s.Time))
}

type inner struct{ id int }

func (i inner) ID() int { return i.id }

type base struct {
	inner
	name string
}

type guarded struct {
	sync.Mutex
	n int
}

type Box[T any] struct {
	Meta
	V T
}

func (b Box[T]) Lit() string {
	type Alias Box[T]
	a := Alias(b)
	return fmt.Sprint(a.V, " ", a.Meta.Describe(), " ", a.Describe())
}

func (b *Box[T]) MarshalJSON() ([]byte, error) {
	type Alias Box[T]
	return json.Marshal((*Alias)(b))
}

type failure struct {
	error
	Code int
}

type set struct {
	sort.Interface
	n int
}

type builder struct {
	*strings.Builder
	n int
}

func generic[K comparable, V any](k K, v V) (string, V) {
	type Pair struct {
		inner
		k K
		v V
	}
	type Alias Pair
	a := Alias{inner{4}, k, v}
	return fmt.Sprint(a.ID(), a.k), Pair(a).v
}

func locals() {
	type D Event
	type E base
	type G guarded
	type F failure
	type S set
	type B builder
	type ID base
	d := D{Meta{"d"}, 1, 0}
	e := E{inner{1}, "e"}
	fmt.Println(d.ID, d.Describe(), e.name, e.inner.ID(), e.ID(), base(e).ID())
	g := G{n: 1}
	g.Lock()
	fmt.Println(g.TryLock(), g.n)
	f := F{errors.New("no"), 3}
	fmt.Println(f, f.Error(), failure(f).Code)
	s := S{sort.StringSlice{"b", "a"}, 2}
	sort.Sort(s)
	fmt.Println(s.Len(), s.Interface)
	b := B{&strings.Builder{}, 0}
	b.WriteString("text")
	fmt.Fprint(b, "!")
	fmt.Println(b.String(), ID{inner{8}, "i"}.ID())
	k := d.SetKind
	k("changed")
	var n interface{ Describe() string } = d
	fmt.Println(n.Describe(), d.private(), any(d).(interface{ Describe() string }).Describe())
}

var Literal = func() string {
	type Alias base
	return fmt.Sprint(Alias{inner{6}, "l"}.ID())
}()

func init() {
	type Alias base
	if (Alias{inner{7}, ""}).ID() != 7 {
		panic("init")
	}
}

func exported() {
	e := Event{Meta{"click"}, 7, 1500 * time.Millisecond}
	data, err := json.Marshal(e)
	fmt.Println(string(data), err)
	var back Event
	fmt.Println(json.Unmarshal(data, &back), back.ID, back.When, back.Describe())
	fmt.Println(Stamp{time.Unix(0, 0).UTC(), "utc"}.Text())
	fmt.Println(Box[int]{Meta{"box"}, 3}.Lit(), Box[string]{V: "s"}.Lit())
	data, err = json.Marshal(&Box[[]int]{Meta{"b"}, []int{1}})
	fmt.Println(string(data), err)
	fmt.Println(generic("k", 1.5))
	locals()
	fmt.Println(Literal)
}

func main() { exported() }
