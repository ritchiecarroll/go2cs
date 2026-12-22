package lib

import (
	"fmt"
	u "unsafe"
)

type pair struct {
	a int8
	b int64
}

// RenamedSize names them through a renamed import.
func RenamedSize[S fmt.Stringer](s S) string {
	return fmt.Sprint(s.String(), u.Sizeof(s), (u.Alignof)(s), u.Sizeof(pair{}), u.Offsetof(pair{}.b))
}

// Name only calls String and shows s, so its S keeps its C# constraint.
func Name[S fmt.Stringer](s S) string { return fmt.Sprintf("%s %T %v", s.String(), s, any(s) != nil) }

func Last[S fmt.Stringer](ss []S) (int, S) {
	if len(ss) > 3 {
		_ = ss[3].String()
	}

	return len(ss), ss[len(ss)-1]
}

func First[S fmt.Stringer](ss []S) S { _ = ss[0].String(); return ss[0] }
