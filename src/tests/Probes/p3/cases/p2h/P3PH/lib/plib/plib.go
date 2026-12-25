package plib

import "fmt"

type Namer interface{ String() string }

type Wide interface {
	fmt.Stringer
	Extra() int
}

type CmpStr interface {
	comparable
	String() string
}

type Getter[V any] interface{ Get() V }

func Name[S fmt.Stringer](s S) string { return "name:" + s.String() }

func Own[S Namer](s S) string { return "own:" + s.String() }

func W[S Wide](s S) string { return fmt.Sprint("wide:", s.String(), s.Extra()) }

func C[S CmpStr](a, b S) string { return fmt.Sprint("cmp:", a.String(), a == b) }

func G[S Getter[int]](s S) int { return s.Get() + 1 }

func Two[A fmt.Stringer, B Namer](a A, b B) string { return a.String() + "/" + b.String() }
