package xpkgvar

import "errors"

// Node is what the pointer variables hold, and Namer an interface with a method.
type Node struct{ N int }

func (n Node) Name() string { return "node" }

type Namer interface{ Name() string }

// The variables whose type is a pointer or an interface: a plain field in the converted package.
var (
	Err     = errors.New("first")
	NoErr   error
	Any     any   = 1
	Iface   Namer = Node{1}
	Ptr           = &Node{1}
	NoPtr   *Node
	Lazy    = build()
	Own     = &Node{2}
	ownAddr = &Own
)

func build() *Node { return &Node{40} }

// SameOwn compares an importer's address of Own with this package's.
func SameOwn(p **Node) bool { return p == ownAddr }

// State reads the variables inside their own package.
func State() (string, int) { return Err.Error(), Ptr.N }
