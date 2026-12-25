package main

import "fmt"

type listNode struct {
	Groups []struct {
		Content string
		Users   struct{ Total int }
	} `graphql:"x"`
}

type replyNode struct {
	ID     string
	Groups []struct {
		Content string
		Users   struct{ Total int }
	}
}

func mapReply(n replyNode) string { return n.ID }

type commentNode struct {
	ID      string
	Replies struct {
		Total int
		Nodes []replyNode
	} `graphql:"replies(last: 4)"`
}

type client struct{}

func (c *client) Replies(n int) int {
	var query struct {
		Node struct {
			Comment struct {
				ID      string
				Replies struct {
					Total    int
					PageInfo struct{ End string }
					Nodes    []replyNode
				} `graphql:"replies(first: $first)"`
			} `graphql:"... on Comment"`
		} `graphql:"node(id: $id)"`
	}
	query.Node.Comment.Replies.Nodes = make([]replyNode, n)
	var l listNode
	var k commentNode
	for i, r := range query.Node.Comment.Replies.Nodes {
		_ = i
		mapReply(r)
	}
	fmt.Println(&query != nil)
	return len(query.Node.Comment.Replies.Nodes) + len(l.Groups) + len(k.Replies.Nodes)
}

func main() { fmt.Println((&client{}).Replies(2)) }
