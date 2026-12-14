// UnrelatedInstantiationsLoad pins structs that use one generic struct at several unrelated instantiations, the
// shape of typescript-go's internal/packagejson: Fields holds Expected[ContentMapperFields], and
// ContentMapperFields holds Expected[[]string] and Expected[bool]. No type reaches itself, and .NET's type loader
// keys a pending load by its instantiation, so loading Expected[ContentMapperFields] does not make Expected[bool]
// one of the types being loaded. go2cs refused the package (GO2CS2021) while it keyed every instantiation by its
// generic definition.
//
// Two more shapes load the same way: a struct that reaches only itself (Tree through Expected[[]Tree]) while
// Expected[Tree] loads from Forest, and Expected nested in its own instantiation through Outer and Inner. A true
// cycle through these instantiations is still refused; TestStructLoadCycleRefused pins that, because a refused
// package does not convert and so cannot be a row.
package main

import "fmt"

type Expected[T any] struct {
	actualJSONType string
	Null           bool
	Valid          bool
	Value          T
}

func (e *Expected[T]) IsPresent() bool {
	return e.Valid && !e.Null
}

func (e *Expected[T]) GetValue() (T, bool) {
	if !e.IsPresent() {
		var zero T
		return zero, false
	}

	return e.Value, true
}

func present[T any](v T, jsonType string) Expected[T] {
	return Expected[T]{actualJSONType: jsonType, Valid: true, Value: v}
}

type ContentMapperFields struct {
	Exec            Expected[[]string]
	CompilerOptions Expected[[]string]
	DynamicConfig   Expected[bool]
}

// Fields loads Expected[ContentMapperFields] before any other instantiation of Expected, as packagejson's does.
type Fields struct {
	ContentMapper Expected[ContentMapperFields]
	Name          Expected[string]
}

// Tree reaches only itself, through Expected[[]Tree], while Forest loads Expected[Tree].
type Tree struct {
	Label string
	Kids  Expected[[]Tree]
}

type Forest struct {
	Root Expected[Tree]
}

// Outer holds Expected[Inner] and Inner holds Expected[int]: no recursion at all.
type Inner struct{ E Expected[int] }

type Outer struct{ M Expected[Inner] }

func fieldsShape() {
	var f Fields
	fmt.Println("zero:", f.Name.IsPresent(), f.ContentMapper.IsPresent(), f.ContentMapper.Value.DynamicConfig.Valid)

	f.Name = present("pkg", "string")
	f.ContentMapper = present(ContentMapperFields{
		Exec:          present([]string{"node", "main.js"}, "array"),
		DynamicConfig: present(true, "boolean"),
	}, "object")
	f.ContentMapper.Value.CompilerOptions = Expected[[]string]{actualJSONType: "null", Valid: true, Null: true}

	copied := f
	copied.ContentMapper.Value.DynamicConfig.Value = false

	cm, ok := f.ContentMapper.GetValue()
	exec, execOK := cm.Exec.GetValue()
	opts, optsOK := cm.CompilerOptions.GetValue()
	dyn, _ := cm.DynamicConfig.GetValue()

	fmt.Println("fields:", f.Name.Value, ok, exec, execOK, len(opts), optsOK, cm.CompilerOptions.actualJSONType, dyn)
	fmt.Println("copy:", copied.ContentMapper.Value.DynamicConfig.Value, f.ContentMapper.Value.DynamicConfig.Value)
}

func treeShape() {
	leaf := Tree{Label: "leaf"}
	mid := Tree{Label: "mid", Kids: present([]Tree{leaf, {Label: "leaf2"}}, "array")}
	forest := Forest{Root: present(Tree{Label: "root", Kids: present([]Tree{mid}, "array")}, "object")}

	root, _ := forest.Root.GetValue()
	kids, _ := root.Kids.GetValue()
	grandkids, _ := kids[0].Kids.GetValue()

	fmt.Println("tree:", root.Label, len(kids), kids[0].Label, len(grandkids), grandkids[1].Label, leaf.Kids.IsPresent())
}

func nestedShape() {
	o := Outer{M: present(Inner{E: present(2, "number")}, "object")}
	inner, ok := o.M.GetValue()
	n, nOK := inner.E.GetValue()

	fmt.Println("nested:", n, ok && nOK)
}

func main() {
	fieldsShape()
	treeShape()
	nestedShape()
}
