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

// touch takes its receiver's address and then writes through the receiver: the write must reach the
// caller's node, not a copy of it (P3's read of C2).
func (n *Node) touch() {
	q := &n
	_ = q
	n.val++
}

// touchCompared only compares the address it takes.
func (n *Node) touchCompared() bool {
	n.val += 10
	return &n != nil
}

// hop passes the receiver's address as a **Node.
func (n *Node) hop() string {
	advance(&n)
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

	ptr := &Node{val: 1, next: &Node{val: 2}}
	ptr.touch()
	fmt.Println("touch on a pointer:", ptr.val)
	compared := ptr.touchCompared()
	fmt.Println("compared on a pointer:", compared, ptr.val)
	var val Node = Node{val: 5, next: &Node{val: 6}}
	val.touch()
	fmt.Println("touch on a value:", val.val)
	compared = val.touchCompared()
	fmt.Println("compared on a value:", compared, val.val)
	hopped := ptr.hop()
	fmt.Println("hop on a pointer:", hopped, ptr.val)
	hopped = val.hop()
	fmt.Println("hop on a value:", hopped, val.val)

	literalUses()
	literalCalls()
}
