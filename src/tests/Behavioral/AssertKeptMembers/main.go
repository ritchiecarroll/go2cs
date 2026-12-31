// AssertKeptMembers guards what a trimmed program needs of the type T in x.(T), for the types that nothing but the
// assertion names: the constructor of the wrapper that a pointer type argument takes, a generic interface over a number,
// the methods of an interface literal. A trimmer that took one of them made the assertion answer false, or true for a
// type without the methods.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"time"
)

type lener interface{ Len() int }

// counted is never passed as a T: only the type argument names it.
type counted struct{ n int }

func (c *counted) Len() int { return c.n }

// boxed is generic, and so is its wrapper.
type boxed[T any] struct{ held []T }

func (b *boxed[T]) Len() int { return len(b.held) }

type other struct{}

func (*other) Len() int { return -7 }

func find[T lener](v any) (T, bool) { found, ok := v.(T); return found, ok }

func lenOf[T lener](v any) (int, bool) {
	if found, ok := find[T](v); ok {
		return found.Len(), true
	}
	return 0, false
}

func must[T lener](v any) (n int, text string) {
	defer func() {
		if r := recover(); r != nil {
			text = fmt.Sprint(r)
		}
	}()
	return v.(T).Len(), "found"
}

// The types of the values are the library's, so no conversion here pairs one with an interface below.
type sized[T any] interface{ Len() T }

type seconds[T any] interface{ Seconds() T }

func generic(v any) {
	_, lenInt := v.(sized[int])
	_, lenText := v.(sized[string])
	s, secFloat := v.(seconds[float64])
	_, secInt := v.(seconds[int])
	fmt.Println(lenInt, lenText, secFloat, secInt)

	if secFloat {
		fmt.Println(s.Seconds())
	}
}

func literal(v any) {
	_, reads := v.(interface{ ReadByte() (byte, error) })
	_, rounds := v.(interface {
		Round(time.Duration) time.Duration
	})
	_, neither := v.(interface{ Launch(int) string })
	fmt.Println(reads, rounds, neither)
}

func kind(v any) string {
	switch v := v.(type) {
	case nil:
		return "nil"
	case interface{ Launch(int) string }:
		return "launcher"
	case interface{ Seconds() float64 }:
		return fmt.Sprint("seconds ", v.Seconds())
	case *counted:
		return fmt.Sprint("counted ", v.n)
	case struct{ A int }:
		return fmt.Sprint("struct ", v.A)
	case error:
		return "error " + v.Error()
	}
	return "other"
}

func main() {
	fmt.Println(lenOf[*counted](&counted{3}))
	fmt.Println(lenOf[*counted](&other{}))
	fmt.Println(lenOf[*counted](nil))
	fmt.Println(lenOf[*boxed[string]](&boxed[string]{[]string{"a", "b"}}))
	fmt.Println(lenOf[*boxed[string]](&boxed[int]{[]int{1}}))
	fmt.Println(must[*counted](&counted{4}))
	fmt.Println(must[*counted](5))

	buffer := bytes.NewBufferString("four")
	generic(buffer)
	generic(90 * time.Second)
	generic(3)

	literal(buffer)
	literal(time.Minute)
	literal("text")

	for _, v := range []any{nil, time.Minute, &counted{6}, struct{ A int }{7}, errors.New("eight"), &fs.PathError{Op: "open", Path: "nine", Err: fs.ErrNotExist}, 10} {
		fmt.Println(kind(v))
	}
}
