// unplacedAnonTypes.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"errors"
	"go/ast"
	"go/types"
	"io/fs"
	"os"
	"slices"
	"strings"
)

// An unnamed struct or interface takes its C# name where a site lifts it, and each site looks for the one its declaration
// is about: a field for the struct its type is made of, a composite literal for the one it builds. Go writes such a type in
// other places too: as the type argument of a field, `Rows []Box[struct{ N int }]`, or as the second one in one type,
// `map[struct{ A int }]struct{ B int }`. Those render as a deferred marker, and nothing declared what it names.
//
// So once every file is visited, each literal that a marker names and no site lifted is declared here, at the end of the file
// that writes it first. A literal over a type parameter belongs to its function, which declares it where it first names it
// (liftFunctionAnonLiteral).

// visitedFile is a file of the conversion that is written, with the visitor that converted it.
type visitedFile struct {
	visitor        *Visitor
	file           *ast.File
	outputFileName string
}

// anonLiteral is the first place a package writes an unnamed type.
type anonLiteral struct {
	expr ast.Expr
	in   *visitedFile
	name string
}

// liftUnplacedAnonTypes declares the literals that the files' markers name and no site has lifted.
func liftUnplacedAnonTypes(files []*visitedFile) {
	var pending []string
	var literals map[string]anonLiteral
	added := map[*visitedFile]string{}

	for _, visited := range files {
		content, err := os.ReadFile(visited.outputFileName)

		if errors.Is(err, fs.ErrNotExist) {
			continue
		}

		if err != nil {
			refuseMarkerPass(visited.outputFileName, "cannot read the file to resolve its dynamic type markers: "+err.Error())
			continue
		}

		unresolved := unresolvedDynamicTypeSignatures(string(content))
		pending = append(pending, unresolved...)
	}

	for len(pending) > 0 {
		signature := pending[0]
		pending = pending[1:]

		if lookupAnyDynamicTypeName(signature) != "" {
			continue
		}

		if literals == nil {
			literals = anonLiteralsOf(files)
		}

		literal, ok := literals[signature]

		if !ok {
			continue
		}

		name, text := literal.in.visitor.declareAnonLiteral(literal)
		added[literal.in] += text

		// The visit does not register an imported package's lift, which it names and does not declare.
		if lookupAnyDynamicTypeName(signature) == "" {
			registerDynamicTypeName(signature, name)
		}

		// Its fields can write another one.
		unresolved := unresolvedDynamicTypeSignatures(text)
		pending = append(pending, unresolved...)
	}

	for _, visited := range files {
		if text := added[visited]; text != "" {
			visited.appendDeclarations(text)
		}
	}
}

// unresolvedDynamicTypeSignatures answers the signatures of text's dynamic-type markers that no registry names.
func unresolvedDynamicTypeSignatures(text string) (signatures []string) {
	for {
		start := strings.Index(text, dynamicTypeMarkerPrefix)

		if start < 0 {
			return signatures
		}

		text = text[start+len(dynamicTypeMarkerPrefix):]
		length := strings.Index(text, dynamicTypeMarkerSuffix)

		if length < 0 {
			return signatures
		}

		if signature, decoded := dynamicTypeMarkerSignature(text[:length]); decoded && lookupAnyDynamicTypeName(signature) == "" {
			signatures = append(signatures, signature)
		}
	}
}

// anonLiteralsOf finds the first place each unnamed struct and interface is written, by its lift signature, and names it after
// the declaration that holds it, as the other lifts are: `Page_Rows` for a field, `row` for a variable, `load_type` in a
// function.
func anonLiteralsOf(files []*visitedFile) map[string]anonLiteral {
	literals := map[string]anonLiteral{}

	for _, visited := range files {
		var stack []ast.Node

		ast.Inspect(visited.file, func(node ast.Node) bool {
			if node == nil {
				stack = stack[:len(stack)-1]
				return true
			}

			stack = append(stack, node)

			switch literal := node.(type) {
			case *ast.StructType:
				if isEmptyStruct(literal) {
					return true
				}
			case *ast.InterfaceType:
				if isEmptyInterface(literal) {
					return true
				}
			default:
				return true
			}

			t := visited.visitor.info.TypeOf(node.(ast.Expr))

			if t == nil {
				return true
			}

			signature := liftSignature(t)

			// A struct over the type parameters of a generic declaration goes by its own key.
			if mentionsTypeParam(t, map[types.Type]bool{}) {
				structType, _ := node.(*ast.StructType)
				lift := genericStructLiftDeclaration(structType)

				if lift == nil || assertedUnnamed(t) {
					return true
				}

				signature = lift.key
			}

			if literals[signature].expr == nil {
				literals[signature] = anonLiteral{node.(ast.Expr), visited, anonLiteralName(stack)}
			}

			return true
		})
	}

	return literals
}

// anonLiteralName joins the names of the declarations around the last node of stack: a function's, or a type's and its
// field's, or a variable's.
func anonLiteralName(stack []ast.Node) string {
	var names []string

	for _, node := range stack[:len(stack)-1] {
		switch node := node.(type) {
		case *ast.FuncDecl:
			return node.Name.Name + "_type"
		case *ast.TypeSpec:
			names = append(names, node.Name.Name)
		case *ast.ValueSpec:
			names = append(names, node.Names[0].Name)
		case *ast.Field:
			if len(node.Names) > 0 {
				names = append(names, node.Names[0].Name)
			}
		}
	}

	if len(names) == 0 || names[len(names)-1] == "_" {
		names = append(names, "type")
	}

	return strings.Join(names, "_")
}

// liftFunctionAnonLiteral lifts t, an unnamed type over the type parameters of the function being converted, from the first
// literal of it that the function writes. The function's other literals of the type take the same lift.
func (v *Visitor) liftFunctionAnonLiteral(t types.Type, signature string) (name string) {
	if !v.inFunction || v.currentFuncDecl == nil || !mentionsTypeParam(t, map[types.Type]bool{}) || assertedUnnamed(t) {
		return ""
	}

	ast.Inspect(v.currentFuncDecl, func(node ast.Node) bool {
		expr, isExpr := node.(ast.Expr)

		if name != "" || !isExpr {
			return name == ""
		}

		switch literal := expr.(type) {
		case *ast.StructType:
			if literalType := v.getType(literal, false); literalType != nil && liftSignature(literalType) == signature {
				name = v.liftedUseReference(v.visitStructType(literal, literalType, "type", nil, true, nil), literalType)
			}
		case *ast.InterfaceType:
			if literalType := v.getType(literal, false); literalType != nil && liftSignature(literalType) == signature {
				v.visitInterfaceType(literal, literalType, "type", nil, true, nil)
				name, _ = v.liftedNameFor(literalType)
			}
		}

		return true
	})

	if name != "" {
		v.liftedTypeMap[t] = name
	}

	return name
}

// assertedUnnamed reports whether the package asserts a value to a type written with an unnamed type of t's members. Over a
// type parameter t has a lift of its own in each function that writes it, and none of them is the lift of `struct{ V int }`.
// The assertion would answer false where Go answers true, so such a type stays refused by name.
func assertedUnnamed(t types.Type) bool {
	members := memberNames(t)

	return slices.ContainsFunc(packageAssertedAnonTypes, func(asserted types.Type) bool {
		return slices.Equal(memberNames(asserted), members)
	})
}

// memberNames returns the names of an unnamed struct's fields, or of an unnamed interface's methods.
func memberNames(t types.Type) (names []string) {
	switch t := t.(type) {
	case *types.Struct:
		for i := range t.NumFields() {
			names = append(names, t.Field(i).Id())
		}
	case *types.Interface:
		for i := range t.NumMethods() {
			names = append(names, t.Method(i).Id()+"()")
		}
	}

	return names
}

// declareAnonLiteral writes the declaration of a literal as one of the package's own.
func (v *Visitor) declareAnonLiteral(literal anonLiteral) (name, declaration string) {
	body, inFunction, indentLevel := v.outputBuilder, v.inFunction, v.indentLevel

	defer func() { v.outputBuilder, v.inFunction, v.indentLevel = body, inFunction, indentLevel }()

	v.outputBuilder, v.inFunction, v.indentLevel = &strings.Builder{}, false, 0

	switch expr := literal.expr.(type) {
	case *ast.StructType:
		name = v.visitStructType(expr, v.getType(expr, false), literal.name, nil, true, nil)
	case *ast.InterfaceType:
		name = v.visitInterfaceType(expr, v.getType(expr, false), literal.name, nil, true, nil)
	}

	return name, v.outputBuilder.String()
}

// appendDeclarations writes text at the end of the file's own class, or in another part of it where a method holder closes the
// file. What is above keeps its lines, which the position map has recorded.
func (visited *visitedFile) appendDeclarations(text string) {
	v := visited.visitor
	content, err := os.ReadFile(visited.outputFileName)

	if err != nil {
		refuseMarkerPass(visited.outputFileName, "cannot read the file to add the unnamed types it writes: "+err.Error())
		return
	}

	text = strings.Trim(text, "\r\n") + v.newline + v.newline
	end := "} // end " + v.fileClassName + v.newline

	if body, ok := strings.CutSuffix(string(content), end); ok {
		text = body + text + end
	} else {
		text = string(content) + v.newline + "partial class " + v.fileClassName + " {" + v.newline + v.newline + text + end
	}

	if err := os.WriteFile(visited.outputFileName, uniformLineEndings([]byte(text)), 0644); err != nil {
		refuseMarkerPass(visited.outputFileName, "cannot write the unnamed types that the file writes: "+err.Error())
	}
}
