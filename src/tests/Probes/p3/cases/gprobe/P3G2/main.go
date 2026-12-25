// Review probe: time.Time, bytes.Buffer, a named slice and an error promoted into generic structs.
package main

import (
	"bytes"
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"sort"
	"strings"
	"time"
)

type stamped[T any] struct {
	time.Time
	v T
}

type event struct{ stamped[int] }

type buf[T any] struct {
	bytes.Buffer
	last T
}

type byLen[T any] struct {
	sort.StringSlice
	t T
}

type failure[T any] struct {
	*os.PathError
	code T
}

type own[T any] struct {
	time.Time
	v T
}

func (o own[T]) String() string { return fmt.Sprint("own ", o.v) }

type pair[A, B any] struct {
	stamped[A]
	b B
}

func main() {
	at := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	s := stamped[string]{at, "x"}
	fmt.Println("01", s)
	j, err := json.Marshal(s)
	fmt.Println("02", string(j), err)
	_, st := any(s).(fmt.Stringer)
	_, jm := any(s).(json.Marshaler)
	_, ju := any(&s).(json.Unmarshaler)
	_, juv := any(s).(json.Unmarshaler)
	_, tm := any(s).(encoding.TextMarshaler)
	fmt.Println("03", st, jm, ju, juv, tm)
	err = json.Unmarshal([]byte(`"2025-06-07T08:09:10Z"`), &s)
	fmt.Println("04", err, s.Year(), s.Month(), s.v, s.Time.Year())
	fmt.Println("05", s.Add(time.Hour).Hour(), s.Before(at), s.Equal(s.Time), fmt.Sprintf("%v|%s|%d", s, s, s.Unix()))
	txt, err := s.MarshalText()
	fmt.Println("06", string(txt), err)

	e := event{stamped[int]{at, 7}}
	fmt.Println("07", e)
	j, err = json.Marshal(e)
	fmt.Println("08", string(j), err)
	j, err = json.Marshal(&e)
	fmt.Println("09", string(j), err)
	err = json.Unmarshal([]byte(`"2030-01-01T00:00:00Z"`), &e)
	fmt.Println("10", err, e.Year(), e.v)
	_, st = any(e).(fmt.Stringer)
	_, ju = any(&e).(json.Unmarshaler)
	fmt.Println("11", st, ju)

	fmt.Println("12", reflect.TypeOf(s).NumMethod() == reflect.TypeOf(at).NumMethod(), reflect.TypeOf(&s).NumMethod() == reflect.TypeOf(&at).NumMethod(),
		reflect.TypeOf(e).NumMethod() == reflect.TypeOf(at).NumMethod())
	fmt.Println("13", reflect.ValueOf(s).MethodByName("Year").Call(nil)[0].Int(), reflect.ValueOf(&e).MethodByName("Year").Call(nil)[0].Int())

	var b buf[int]
	fmt.Fprintf(&b, "a%d", 1)
	b.WriteString("x")
	io.WriteString(&b, "y")
	io.Copy(&b, strings.NewReader("zz"))
	_, w := any(&b).(io.Writer)
	_, wv := any(b).(io.Writer)
	_, rf := any(&b).(io.ReaderFrom)
	fmt.Println("14", b.String(), b.Len(), w, wv, rf)
	fmt.Println("15", &b)
	var wr io.Writer = &b
	wr.Write([]byte("!"))
	fmt.Println("16", b.Buffer.String())

	bl := byLen[int]{sort.StringSlice{"c", "a", "b"}, 1}
	sort.Sort(bl)
	_, si := any(bl).(sort.Interface)
	fmt.Println("17", bl.StringSlice, si, bl.Len())
	bl.Sort()
	fmt.Println("18", bl.Search("b"))

	var ferr error = failure[int]{&os.PathError{Op: "open", Path: "/x", Err: os.ErrNotExist}, 3}
	fmt.Println("19", ferr, errors.Is(ferr, os.ErrNotExist), errors.Unwrap(ferr) == os.ErrNotExist)
	var pe *os.PathError
	fmt.Println("20", errors.As(ferr, &pe), ferr.(failure[int]).Timeout())

	o := own[int]{at, 5}
	fmt.Println("21", o, o.String(), o.Year())
	j, err = json.Marshal(o)
	fmt.Println("22", string(j), err)

	p := pair[string, bool]{stamped[string]{at, "q"}, true}
	fmt.Println("23", p, p.v, p.Weekday())
	j, err = json.Marshal(p)
	fmt.Println("24", string(j), err)
	ps := []fmt.Stringer{s, e, o, p, &s, &p}
	for i, x := range ps {
		fmt.Println("25", i, x.String())
	}
	m := map[stamped[int]]string{{at, 1}: "one"}
	fmt.Println("26", m[stamped[int]{at, 1}], len(m))
}
