package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/big"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type Name string
type Kind uint
type Flags []string
type Table map[string]int
type Hook func() string
type Empty interface{}

type Point struct{ X, Y int }

func (p Point) String() string { return fmt.Sprint(p.X, "-", p.Y) }

type Node struct{ name string }

func (n *Node) String() string {
	if n == nil {
		return "no node"
	}
	return n.name
}
func (n *Node) Error() string { return "node " + n.String() }

func (n Name) String() string { return "name " + string(n) }
func (h Hook) String() string { return "a hook" }

// Every kind of value that an interface can hold, and the case that Go finds for it.
func find(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int:
		return "int " + strconv.Itoa(x)
	case string:
		return "string " + x
	case Name:
		return "Name " + string(x)
	case Kind:
		return "Kind " + strconv.Itoa(int(x))
	case bool, float64:
		return fmt.Sprint("bool or float64 ", x)
	case Flags:
		return fmt.Sprint("Flags ", len(x))
	case []string:
		return fmt.Sprint("[]string ", len(x))
	case Table:
		return fmt.Sprint("Table ", len(x))
	case [2]int:
		return fmt.Sprint("[2]int ", x[1])
	case Hook:
		return fmt.Sprint("Hook, nil: ", x == nil)
	case func() string:
		return fmt.Sprint("func() string, nil: ", x == nil)
	case Point:
		return "Point " + x.String()
	case *Point:
		return fmt.Sprint("*Point, nil: ", x == nil)
	case *Node:
		return "*Node " + x.String()
	case **Node:
		return "**Node " + (*x).String()
	case *fs.PathError:
		return "*fs.PathError " + x.Op
	case *strconv.NumError:
		return fmt.Sprint("*strconv.NumError, nil: ", x == nil)
	case syscall.Errno:
		return fmt.Sprint("syscall.Errno ", uintptr(x))
	case time.Duration:
		return "time.Duration " + x.String()
	case time.Time:
		return fmt.Sprint("time.Time ", x.IsZero())
	case netip.Addr:
		return "netip.Addr " + x.String()
	case *big.Int:
		return "*big.Int " + x.String()
	case *strings.Reader:
		return fmt.Sprint("*strings.Reader ", x.Len())
	case chan int:
		return fmt.Sprint("chan int ", cap(x))
	case fmt.Stringer:
		return "a Stringer: " + x.String()
	case error:
		return "an error: " + x.Error()
	}
	return "none"
}

// The same value through an interface of this package, of another package, and through two of them.
func through(s fmt.Stringer) string { return find(s) }
func failed(e error) string         { return find(e) }
func both(e error) string {
	var v any = e
	var m Empty = v
	if s, ok := m.(fmt.Stringer); ok {
		return find(s)
	}
	return "no Stringer, " + find(m)
}

// The labels of one case are interfaces alone: each asks the value what it is.
func able(v any) (r string) {
	switch v.(type) {
	case io.Seeker:
		r = "Seeker"
	case io.Reader:
		r = "Reader"
	case interface{ Timeout() bool }:
		r = "Timeout"
	case error:
		r = "error"
	case fmt.Stringer:
		r = "Stringer"
	default:
		r = "none"
	}
	if _, ok := v.(comparable1); ok {
		r += ", comparable1"
	}
	return
}

type comparable1 interface{ IsValid() bool }

func kind[T any](v any) string {
	switch v.(type) {
	case T:
		return "T"
	case *T:
		return "*T"
	case []T:
		return "[]T"
	case error:
		return "error"
	}
	return "none"
}

func main() {
	node, point := &Node{"a"}, Point{1, 2}
	var noNode *Node
	var noPoint *Point
	var noNumber *strconv.NumError
	var noHook Hook
	var noFunc func() string
	_, openErr := os.Open("no/such/file")
	_, numErr := strconv.Atoi("x")

	for _, v := range []any{nil, 7, "text", Name("n"), Kind(3), true, 2.5, Flags{"a"}, []string{"a", "b"}, Table{"a": 1}, [2]int{1, 2},
		Hook(func() string { return "" }), noHook, func() string { return "" }, noFunc, point, &point, noPoint, node, noNode, &node,
		syscall.Errno(2), 90 * time.Second, time.Time{}, netip.MustParseAddr("::2"), big.NewInt(12), strings.NewReader("abc"),
		make(chan int, 3), int32(4), errors.New("plain"), numErr, noNumber, struct{}{}, os.Stdin.Name} {
		fmt.Println(find(v), "|", able(v))
	}
	fmt.Println(through(point), "|", through(&point), "|", through(node), "|", through(noNode), "|", through(Name("s")), "|", through(noHook))
	fmt.Println(through(time.Minute), "|", through(netip.MustParseAddr("::1")), "|", through(big.NewInt(5)), "|", through(fs.FileMode(0o644)))
	fmt.Println(failed(node), "|", failed(noNode), "|", failed(noNumber), "|", failed(syscall.Errno(5)), "|", failed(nil), "|", failed(io.EOF))
	fmt.Println(both(node), "|", both(noNode), "|", both(numErr), "|", both(syscall.Errno(1)))

	var perr *fs.PathError
	fmt.Println(errors.As(openErr, &perr), failed(openErr), "|", able(openErr))
	fmt.Println(kind[int](1), kind[int]([]int{1}), kind[Node](node), kind[Node](noNode), kind[Point](point), kind[Name](Name("a")), kind[Name]("a"),
		kind[time.Duration](time.Second), kind[fs.PathError](openErr), kind[string](openErr))
}
