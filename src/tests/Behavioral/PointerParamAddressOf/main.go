package main

import "fmt"

// Guards `&p` of a POINTER parameter or receiver: the address of the variable that holds the pointer, so a write
// through it re-points p. The pointer-parameter form has no such variable (its box IS the pointer), and `&p` boxed a
// copy of the pointee instead (CS0029 on the write). The parameter is now declared as a heap-boxed local.

type Node struct {
	val  int
	next *Node
}

func (n *Node) String() string {
	if n == nil {
		return "nil"
	}

	return fmt.Sprint(n.val)
}

// advance moves the caller's pointer through a pointer to it.
func advance(pp **Node) {
	*pp = (*pp).next
}

func walk(n *Node) int {
	sum := 0

	for n != nil {
		sum += n.val
		advance(&n)
	}

	return sum
}

func rebindInBody(n *Node) string {
	p := &n
	*p = &Node{val: 30}
	return n.String()
}

func rebindInClosure(n *Node) string {
	f := func() { p := &n; *p = &Node{val: 50} }
	f()
	return n.String()
}

func readAfterRebind(n *Node) (string, string) {
	read := func() string { return n.String() }
	p := &n
	*p = &Node{val: 40}
	return n.String(), read()
}

func deferredRebind(n *Node) (out string) {
	defer func() { out = n.String() }()
	p := &n
	*p = nil
	return "unreached"
}

func goroutineRebind(n *Node) string {
	done := make(chan struct{})
	go func() {
		pp := &n
		*pp = &Node{val: 70}
		close(done)
	}()
	<-done
	return n.String()
}

func nilParam(n *Node) string {
	p := &n
	if *p == nil {
		*p = &Node{val: 80}
	}
	return n.String()
}

func (n *Node) receiverRebind() string {
	p := &n
	*p = n.next
	return n.String()
}

func (n *Node) receiverInClosure() string {
	f := func() { p := &n; *p = &Node{val: 90} }
	f()
	return n.String()
}

func main() {
	list := &Node{val: 1, next: &Node{val: 2, next: &Node{val: 3}}}

	fmt.Println("walk:", walk(list), "list head unchanged:", list)
	fmt.Println("body:", rebindInBody(list), list)
	fmt.Println("closure:", rebindInClosure(list), list)
	fmt.Println(readAfterRebind(list))
	fmt.Println("defer:", deferredRebind(list))
	fmt.Println("go:", goroutineRebind(list))
	fmt.Println("nil:", nilParam(nil))
	fmt.Println("receiver:", list.receiverRebind(), list)
	fmt.Println("receiver closure:", list.receiverInClosure(), list)
}
