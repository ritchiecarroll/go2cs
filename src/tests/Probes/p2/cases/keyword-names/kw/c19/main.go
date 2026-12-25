package main

// Go's rule for a promoted method: the selector x.M names the M at the SHALLOWEST embedding depth, and
// it is legal only when exactly one M sits at that depth. Every section below reaches one method name at
// more than one depth, or reaches a method that needs its receiver's address through more than one value
// embed. It is the TypeScript compiler's ast shape: NodeDefault embeds Node and redeclares some of its
// methods, NodeBase embeds NodeDefault, and the concrete nodes embed NodeBase beside sibling embeds.

import "fmt"

// --- A: methods that need their receiver's address, two and three value embeds down, behind a struct
// with TWO embeds. Root is declared once; Self is declared twice, and aDefault's shadows aNode's.

type aNode struct{ k int }

func (n *aNode) lock() *aNode  { return n }
func (n *aNode) event() *aNode { return n }

type aDefault struct {
	aNode
	hits int
}

func (d *aDefault) event() *aNode {
	d.hits++
	return &d.aNode
}

type aBase struct{ aDefault }

type aSide struct{ f int }

func (s *aSide) Flag() int { return s.f }

type aStmt struct {
	aBase
	aSide
}

type aIf struct{ aStmt }

type selfer interface {
	lock() *aNode
	event() *aNode
}

// --- B: one name through two direct embeds at DIFFERENT depths. Depth 1 wins.

type bDeep struct{}

func (d *bDeep) checked() string { return "deep" }

type bMid struct{ bDeep }

type bFlat struct{}

func (f *bFlat) checked() string { return "flat" }

type bBoth struct {
	bMid
	bFlat
}

type bOuter struct{ bBoth }

// The same with the empty winning embed listed FIRST.

type bFirst struct {
	bFlat
	bMid
}

type bFirstOuter struct{ bFirst }

type namer interface{ checked() string }

// The same, where the shallow method returns its receiver.

type bFlow struct{ n int }

func (f *bFlow) params() *bFlow { return f }

type bNode struct{}

func (n *bNode) params() *bFlow { return nil }

type bNodeBase struct{ bNode }

type bStmt struct {
	bNodeBase
	bFlow
}

type bIf struct{ bStmt }

type flowData interface{ params() *bFlow }

// --- C: cDefault.sealed shadows cNode.sealed. The shadowing method takes a field's address; the
// shadowed one does not.

type cNode struct{ k int }

func (n *cNode) sealed() int { return n.k }

type cDefault struct{ cNode }

func (d *cDefault) sealed() int {
	p := &d.cNode
	return p.k + 100
}

type cBase struct{ cDefault }

type cStmt struct{ cBase }

type visitor interface{ sealed() int }

// --- D: dPair reaches Tag twice at one depth, so dPair has no Tag. dAll reaches Tag once at depth 1
// (dTop) and twice at depth 2 (through dPair), so dAll.fixed is dTop.fixed.

type dLeft struct{}

func (l *dLeft) fixed() string { return "left" }

type dRight struct{}

func (r *dRight) fixed() string { return "right" }

type dPair struct {
	dLeft
	dRight
}

type dTop struct{}

func (t *dTop) fixed() string { return "top" }

type dAll struct {
	dPair
	dTop
}

type dOuter struct{ dAll }

type tagger interface{ fixed() string }

// --- E: inside the one embed eFork, Pick sits at depth 1 (eNear) and at depth 2 (eFar) with a
// DIFFERENT signature. The promoted Pick has eNear's signature.

type eFar struct{}

func (f *eFar) stackalloc(n int) int { return n }

type eVia struct{ eFar }

type eNear struct{}

func (n *eNear) stackalloc() string { return "near" }

type eFork struct {
	eVia
	eNear
}

type eOuter struct{ eFork }

type picker interface{ stackalloc() string }

// --- F: a tie at the shallowest depth promotes nothing: Tie sits three times at depth 2.

type fOne struct{}

func (o *fOne) operator() string { return "one" }

type fTwo struct{}

func (t *fTwo) operator() string { return "two" }

type fBoth struct {
	fOne
	fTwo
}

type fDeep struct{}

func (d *fDeep) operator() string { return "deep" }

type fWrap struct{ fDeep }

type fAll struct {
	fBoth
	fWrap
}

type tier interface{ operator() string }

// --- G: the ast chain in miniature. A node's data is an interface with unexported members; concrete
// nodes satisfy it through gBase and the sibling bases, and gNode's own methods call back through it.

type gFacts int

type gVisitor struct{ visits int }

type gData interface {
	internal() *gNode
	base(v *gVisitor) *gNode
	ref() *gFlowBase
	out() int
	is(m int)
	as() gFacts
	object(self gData) gFacts
	string_() gFacts
}

type gNode struct {
	Kind   int
	Parent *gNode
	data   gData
}

func (n *gNode) internal() *gNode        { return n }
func (n *gNode) base(v *gVisitor) *gNode { return n.data.base(v) }
func (n *gNode) ref() *gFlowBase         { return n.data.ref() }
func (n *gNode) out() int                { return n.data.out() }
func (n *gNode) string_() gFacts         { return n.data.string_() }

type gDefault struct{ gNode }

func (node *gDefault) internal() *gNode { return &node.gNode }
func (node *gDefault) base(v *gVisitor) *gNode {
	v.visits++
	return node.internal()
}
func (node *gDefault) ref() *gFlowBase { return nil }
func (node *gDefault) out() int        { return 0 }
func (node *gDefault) is(m int)        {}
func (node *gDefault) as() gFacts      { return 1 }
func (node *gDefault) object(self gData) gFacts {
	return self.as() + 10
}
func (node *gDefault) string_() gFacts {
	return node.data.object(node.data) + 100
}

type gBase struct{ gDefault }

type gFlowBase struct{ flow int }

func (node *gFlowBase) ref() *gFlowBase { return node }

type gStmtBase struct {
	gBase
	gFlowBase
}

type gTypeSyntax struct{}

func (node *gTypeSyntax) as() gFacts      { return 2 }
func (node *gTypeSyntax) string_() gFacts { return 3 }

type gTypeBase struct {
	gTypeSyntax
	gBase
}

type gModsBase struct{ mods int }

func (node *gModsBase) out() int { return node.mods }
func (node *gModsBase) is(m int) { node.mods = m }

type gIf struct {
	gStmtBase
	cond int
}

type gVarStmt struct {
	gStmtBase
	gModsBase
}

type gUnion struct {
	gTypeBase
	n int
}

func (node *gUnion) as() gFacts { return 7 }

// An intermediate base over gTypeBase, and a concrete node over it that declares nothing itself.

type gTypeArgsBase struct{ gTypeBase }

type gRef struct {
	gTypeArgsBase
	name int
}

type gToken struct{ gBase }

func newNode(kind int, data gData) *gNode {
	n := data.internal()
	n.Kind = kind
	n.data = data
	return n
}

func main() {
	// A
	as := &aStmt{}
	as.k, as.f = 2, 7
	ai := &aIf{}
	ai.k, ai.f = 3, 8
	var sx selfer = as
	var sy selfer = ai
	_, aok := any(ai).(selfer)
	fmt.Println("A", as.event().k, ai.event().k, sx.event().k, sy.event() == &ai.aNode, ai.Flag(), aok)
	fmt.Println("A", as.lock().k, ai.lock().k, sx.lock().k, sy.lock() == &ai.aNode, as.hits, ai.hits)

	// B
	bb := &bBoth{}
	bo := &bOuter{}
	var nx namer = bb
	var ny namer = bo
	fmt.Println("B", bb.checked(), bo.checked(), nx.checked(), ny.checked())

	bf := &bFirst{}
	bfo := &bFirstOuter{}
	nx, ny = bf, bfo
	fmt.Println("B", bf.checked(), bfo.checked(), nx.checked(), ny.checked())

	bs := &bStmt{}
	bs.n = 4
	bi := &bIf{}
	bi.n = 5
	var fx flowData = bs
	var fy flowData = bi
	fmt.Println("B", bs.params().n, bi.params().n, fx.params().n, fy.params() == &bi.bFlow)

	// C
	cb := &cBase{}
	cb.k = 1
	cs := &cStmt{}
	cs.k = 2
	var vx visitor = cb
	var vy visitor = cs
	fmt.Println("C", cb.sealed(), cs.sealed(), vx.sealed(), vy.sealed())

	// D
	da := &dAll{}
	do := &dOuter{}
	var tx tagger = da
	var ty tagger = do
	_, pairOk := any(&dPair{}).(tagger)
	fmt.Println("D", da.fixed(), do.fixed(), tx.fixed(), ty.fixed(), pairOk)

	// E
	ef := &eFork{}
	eo := &eOuter{}
	var px picker = ef
	var py picker = eo
	fmt.Println("E", ef.stackalloc(), eo.stackalloc(), px.stackalloc(), py.stackalloc(), eo.eVia.stackalloc(6))

	// F
	_, tieOk := any(&fAll{}).(tier)
	_, bothOk := any(&fBoth{}).(tier)
	_, wrapOk := any(&fWrap{}).(tier)
	fmt.Println("F", tieOk, bothOk, wrapOk)

	// G
	gi := &gIf{}
	gi.flow = 9
	ifNode := newNode(1, gi)
	gv := &gVarStmt{}
	gv.flow = 4
	varNode := newNode(2, gv)
	varNode.data.is(5)
	unionNode := newNode(3, &gUnion{})
	tokenNode := newNode(4, &gToken{})
	refNode := newNode(5, &gRef{})
	v := &gVisitor{}
	fmt.Println("G", ifNode.internal() == ifNode, ifNode.base(v) == ifNode, ifNode.ref().flow,
		ifNode.out(), ifNode.string_(), ifNode.data.object(ifNode.data))
	fmt.Println("G", varNode.ref().flow, varNode.out(), varNode.string_())
	fmt.Println("G", unionNode.ref() == nil, unionNode.string_(),
		unionNode.data.as(), unionNode.data.object(unionNode.data))
	fmt.Println("G", tokenNode.base(v) == tokenNode, tokenNode.ref() == nil,
		tokenNode.string_(), v.visits, ifNode.Kind+varNode.Kind+unionNode.Kind+tokenNode.Kind)
	fmt.Println("G", refNode.internal() == refNode, refNode.string_(), refNode.data.as(),
		refNode.data.object(refNode.data), refNode.out())
}
