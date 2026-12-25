package main

import "fmt"

type listNode struct {
	ID string
}

func fill(p any, s string) {
	switch v := p.(type) {
	case interface{ Set(string) }:
		v.Set(s)
	}
}

func edit(add, remove bool) (node *listNode) {
	if remove {
		var mutation struct {
			Remove struct {
				Labelable struct {
					Discussion struct {
						listNode
					} `graphql:"... on Discussion"`
				}
			} `graphql:"remove"`
		}
		mutation.Remove.Labelable.Discussion.ID = "r"
		fill(&mutation, "x")
		node = &mutation.Remove.Labelable.Discussion.listNode
	}
	if add {
		var mutation struct {
			Add struct {
				Labelable struct {
					Discussion struct {
						listNode
					} `graphql:"... on Discussion"`
				}
			} `graphql:"add"`
		}
		mutation.Add.Labelable.Discussion.ID = "a"
		fill(&mutation, "x")
		node = &mutation.Add.Labelable.Discussion.listNode
	}
	return node
}

func main() { fmt.Println(edit(false, true).ID, edit(true, false).ID, edit(true, true).ID) }
