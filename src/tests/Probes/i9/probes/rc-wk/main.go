package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

var when = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

const text = `"2020-02-29T00:00:00Z"`

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "STOP", r)
		}
	}()
	fmt.Print(name, ": ")
	f()
}

// cache is the entry's example.
type cache[K comparable, V any] struct {
	sync.Mutex
	M map[K]V
}

// plain embeds time.Time, which has Format, String, MarshalJSON and UnmarshalJSON.
type plain[T any] struct {
	time.Time
	v T
}

// all four declared again, each forwards.
type fwd[T any] struct {
	time.Time
	v T
}

func (t fwd[T]) Format(layout string) string       { return t.Time.Format(layout) }
func (t fwd[T]) String() string                    { return t.Time.String() }
func (t fwd[T]) MarshalJSON() ([]byte, error)      { return t.Time.MarshalJSON() }
func (t *fwd[T]) UnmarshalJSON(data []byte) error  { return t.Time.UnmarshalJSON(data) }

// only String declared.
type onlyString[T any] struct {
	time.Time
	v T
}

func (t onlyString[T]) String() string { return t.Time.String() }

// only the JSON pair declared.
type onlyJSON[T any] struct {
	time.Time
	v T
}

func (t onlyJSON[T]) MarshalJSON() ([]byte, error)     { return t.Time.MarshalJSON() }
func (t *onlyJSON[T]) UnmarshalJSON(data []byte) error { return t.Time.UnmarshalJSON(data) }

// conv is converted to the interface where its type is known.
type conv[T any] struct {
	time.Time
	v T
}

// field names its time instead of embedding it.
type field[T any] struct {
	T time.Time
	V T
}

// notGeneric is the same struct without a type parameter.
type notGeneric struct {
	time.Time
	v string
}

func main() {
	pc, file, line, ok := runtime.Caller(0)
	fmt.Printf("caller: %q %d %v %s\n", filepath.Base(file), line, ok, runtime.FuncForPC(pc).Name())
	fmt.Println("caller file empty:", file == "")
	log.SetFlags(log.Lshortfile)
	log.SetOutput(os.Stdout)
	log.Println("short")

	c := &cache[string, int]{M: map[string]int{"a": 1}}
	try("cache println", func() { fmt.Println(c.M, len(fmt.Sprint(c)) > 0) })
	try("cache marshal", func() { b, err := json.Marshal(c); fmt.Println(string(b), err) })

	p := plain[string]{when, "v"}
	try("plain println", func() { fmt.Println(p) })
	try("plain println pointer", func() { fmt.Println(&p) })
	try("plain marshal", func() { b, err := json.Marshal(p); fmt.Println(string(b), err) })
	try("plain unmarshal", func() { var q plain[string]; err := json.Unmarshal([]byte(text), &q); fmt.Println(err, q.Year()) })
	try("plain assert false", func() { _, ok := any(p).(fmt.Formatter); fmt.Println(ok) })
	try("plain assert true", func() { _, ok := any(p).(fmt.Stringer); fmt.Println(ok) })
	try("plain direct", func() { fmt.Println(p.String(), p.Format("2006")) })
	try("plain field println", func() { fmt.Println(p.Time) })
	try("plain field marshal", func() { b, err := json.Marshal(p.Time); fmt.Println(string(b), err) })
	try("plain field unmarshal", func() { var q plain[string]; err := json.Unmarshal([]byte(text), &q.Time); fmt.Println(err, q.Year()) })

	f := fwd[string]{when, "v"}
	try("fwd println", func() { fmt.Println(f) })
	try("fwd println pointer", func() { fmt.Println(&f) })
	try("fwd marshal", func() { b, err := json.Marshal(f); fmt.Println(string(b), err) })
	try("fwd marshal pointer", func() { b, err := json.Marshal(&f); fmt.Println(string(b), err) })
	try("fwd marshal slice", func() { b, err := json.Marshal([]fwd[string]{f}); fmt.Println(string(b), err) })
	try("fwd unmarshal", func() { var q fwd[string]; err := json.Unmarshal([]byte(text), &q); fmt.Println(err, q.Year()) })
	try("fwd assert false", func() { _, ok := any(f).(fmt.Formatter); fmt.Println(ok) })

	s := onlyString[string]{when, "v"}
	try("string println", func() { fmt.Println(s) })
	try("string marshal", func() { b, err := json.Marshal(s); fmt.Println(string(b), err) })

	j := onlyJSON[string]{when, "v"}
	try("json marshal", func() { b, err := json.Marshal(j); fmt.Println(string(b), err) })
	try("json unmarshal", func() { var q onlyJSON[string]; err := json.Unmarshal([]byte(text), &q); fmt.Println(err, q.Year()) })
	try("json println", func() { fmt.Println(j) })

	k := conv[string]{when, "v"}
	try("conv marshal", func() { var m json.Marshaler = k; b, err := json.Marshal(m); fmt.Println(string(b), err) })
	try("conv unmarshal", func() {
		var q conv[string]
		var u json.Unmarshaler = &q
		err := json.Unmarshal([]byte(text), u)
		fmt.Println(err, q.Year())
	})
	try("conv println", func() { var g fmt.Stringer = k; fmt.Println(g) })
	try("conv println string", func() { var g fmt.Stringer = k; fmt.Println(g.String()) })

	d := field[string]{when, "v"}
	try("field println", func() { fmt.Println(d) })
	try("field marshal", func() { b, err := json.Marshal(d); fmt.Println(string(b), err) })

	n := notGeneric{when, "v"}
	try("not generic println", func() { fmt.Println(n) })
	try("not generic marshal", func() { b, err := json.Marshal(n); fmt.Println(string(b), err) })
}
