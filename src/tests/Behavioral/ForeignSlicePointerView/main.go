// A pointer to another package's slice type converts to a pointer to the plain slice. Both are one variable, so what is
// appended through the plain pointer is seen through the other.
package main

import (
	"fmt"

	"ForeignSlicePointerView/dom"
)

func labels(r *dom.Reply) *[]dom.User { return (*[]dom.User)(r.Labels) }

func grow(p *[]int, n int) { *p = append(*p, n) }

func names(users []dom.User) (all string) {
	for _, u := range users {
		all += u.Name
	}

	return all
}

func main() {
	l := dom.Labels{{Name: "a"}, {Name: "b"}}
	reply := &dom.Reply{Labels: &l, Codes: dom.Codes{1}}

	p := labels(reply)
	(*p)[1].Name = "c"
	*p = append(*p, dom.User{Name: "d"})
	fmt.Println(names(l), len(*reply.Labels), p == (*[]dom.User)(&l))

	grow((*[]int)(&reply.Codes), 2)
	reply.Codes.Add(3)
	view := (*[]int)(&reply.Codes)
	*view = (*view)[1:]
	fmt.Println(reply.Codes, len(*view), *(*[]int)(&reply.Codes))

	list := dom.List[string]{"x"}
	plain := (*[]string)(&list)
	*plain = append(*plain, "y")
	list[0] = "z"
	fmt.Println(list, *plain)

	back := (*dom.Codes)(view)
	back.Add(4)
	fmt.Println(*view, reply.Codes)

	var none *dom.Labels
	fmt.Println((*[]dom.User)(none) == nil, labels(&dom.Reply{}) == nil)

	*view = nil
	fmt.Println(reply.Codes == nil, len(*back))
}
