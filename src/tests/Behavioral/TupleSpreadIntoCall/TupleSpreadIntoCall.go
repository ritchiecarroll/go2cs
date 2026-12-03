// Guards a `:=` assignment whose RHS is a call WRAPPING a multi-value call — the inner call's
// results must spread into the outer call's parameters. C# has no splat, so the inner call is
// hoisted into temps (`var (ᴛ1, ᴛ2) = parts(); var r = makeNode(ᴛ1, ᴛ2);`); passing the whole
// tuple as one argument is CS7036. Covers BOTH assignment lowering paths: the single-declare
// block (a value result) AND the mixed/escaping block (a pointer result whose local is heap-boxed
// and so is not counted in declaredCount). Same shape as text/template/parse's rangeControl
// `r := t.newRange(t.parseControl("range"))`, where parseControl returns five values.
package main

import "fmt"

type Node struct {
	a, b int
}

func parts() (int, int) {
	return 3, 4
}

func makeNode(a, b int) *Node {
	return &Node{a: a, b: b}
}

func combine(a, b int) int {
	return a*10 + b
}

// r escapes (returned pointer) → the mixed/escaping assignment branch.
func build() *Node {
	r := makeNode(parts())
	return r
}

// record consumes a multi-value result at STATEMENT position (a bare expression statement, not
// an assignment). Such a call carries no deferredDecls of its own, so the spread hoists through
// the enclosing ExprStmt's hoist buffer instead — testing's
// `registerCover2(deps.InitRuntimeCoverage())`.
func record(a, b int) {
	fmt.Println("recorded:", a, b)
}

// g is a PACKAGE-LEVEL var whose initializer wraps the multi-value call — no statement sink
// exists at all, so the spread spills into a hidden once-evaluated static tuple FIELD emitted
// before this field (`internal static (nint, nint) tupleᴛ1ʗ = parts();` then
// `… g = combine(tupleᴛ1ʗ.Item1, tupleᴛ1ʗ.Item2);`) — net/rpc debug.go's
// `var debug = template.Must(template.New("RPC debug").Parse(debugText))`, CS7036.
var g = combine(parts())

func main() {
	n := build()
	// s is a plain value local → the single-declare assignment branch.
	s := combine(parts())
	fmt.Println(n.a, n.b, s) // 3 4 34

	record(parts()) // statement-level spread → recorded: 3 4

	fmt.Println(g) // 34 — the package-level spread, evaluated once at init

	fmt.Println("spread into interface", nTwo(twoNil()), fmt.Sprint(twoNil()))
	fmt.Println("spread into a Stringer", sTwo(twoNil()))
	var ntn *tn
	fmt.Println("spread through generics", spreadU(ntn), spreadP(&tn{n: 3}))
	deferred()
}

// A spread result landing in an interface parameter converts as a direct argument does: a nil pointer stays a
// typed nil (`*main.tn`, not `<nil>`), and a non-empty interface gets the pointer's method set.
type tn struct{ n int }

func (p *tn) String() string {
	if p == nil {
		return "tn<nil>"
	}
	return fmt.Sprint("tn", p.n)
}

func twoNil() (*tn, *tn) { return nil, &tn{n: 2} }

func nTwo(a, b any) string { return fmt.Sprintf("%T %v %v %v", a, a == nil, b, b == nil) }

func sTwo(a, b fmt.Stringer) string { return a.String() + " " + b.String() }

// The spread through a generic body: a type-parameter result and an erased pointer-core result into `any`, and a
// deferred spread, whose thunk converts each component at invoke time.
func pairU[U any](u U) (U, U) { return u, u }

func spreadU[U any](u U) string { return nTwo(pairU(u)) }

func pairP[T any, P interface{ *T }](p P) (P, P) { return p, nil }

func spreadP[T any, P interface{ *T }](p P) string { return nTwo(pairP(p)) }

func show(a any, b fmt.Stringer) { fmt.Println("deferred spread", nTwo(a, nil), b.String()) }

func deferred() {
	defer show(twoNil())
	fmt.Println("before the deferred spread")
}
