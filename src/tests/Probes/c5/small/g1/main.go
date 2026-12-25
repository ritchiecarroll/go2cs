package main

import "fmt"

type listNode struct {
	Groups []struct {
		Content string
		Users   struct{ Total int }
	} `graphql:"x"`
}

type replyNode struct {
	Groups []struct {
		Content string
		Users   struct{ Total int }
	}
}

type Client struct{}

func (c Client) Get(n int) int {
	var query struct {
		Node struct {
			Nodes []replyNode
		}
	}
	query.Node.Nodes = make([]replyNode, n)
	var l listNode
	return len(query.Node.Nodes) + len(l.Groups)
}

func main() { fmt.Println(Client{}.Get(2)) }
