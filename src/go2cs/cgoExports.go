// cgoExports.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// cgo Phase 5, the same-thread slice (docs/phase4/DESIGN-cgo-phase5-same-thread.md): an //export callback that C calls
// synchronously, on the thread of a goroutine inside a cgo call.
//
// E1: for each //export f, cmd/cgo writes into the types file a wrapper `func _cgoexp_<prefix>_f(a *struct{ p0 T0; …;
// r0 R })` whose body calls f with a's fields, under `//go:cgo_export_dynamic f`. go2cs reads the wrapper and emits into
// the pseudo-package an [UnmanagedCallersOnly] thunk, fᴍexport, over the C primitives of f's parameters and result.
//
// E2: C.f used as a value, f an export, is cmd/cgo's `_Cgo_ptr(_Cfpvar_fp_f)`: go2cs gives _Cfpvar_fp_f the thunk's
// address as an unsafe.Pointer (fᴍfunc), a number no Go storage backs, so `(*[0]byte)(…)` opens a native pointer over
// it and a C function-pointer parameter hands C that address (GoCgoArgs.FunctionPointer). A function value whose C
// function is not an export keeps its refusal.

// cgoExportPrefix starts the name of cmd/cgo's Go wrapper for an export (cmd/cgo/out.go, writeExports).
const cgoExportPrefix = "_cgoexp_"

// cgoExportDirective names the C symbol an export defines, on the line above its wrapper.
const cgoExportDirective = "//go:cgo_export_dynamic "

// cgoExportParam is one parameter of an export: how C hands it over and how Go receives it.
type cgoExportParam struct {
	scalar  *cgoScalar // a C scalar
	void    bool       // unsafe.Pointer: a C void *
	pointee string     // a pointer to a C type: the pointee's Go-side name, minted native
}

// cgoExport is one //export the types file carries a wrapper for.
type cgoExport struct {
	cName    string // the C symbol, //go:cgo_export_dynamic's
	goName   string // the Go function the wrapper calls
	params   []cgoExportParam
	result   *cgoScalar // nil for a function with no result
	position token.Pos
}

// cgoExportFuncValueSuffix names the pseudo-package member that holds an export's thunk address (E2).
const cgoExportFuncValueSuffix = cgoMirrorSuffix + "func"

// cgoExportsOf reads every export wrapper in the types file. A wrapper go2cs cannot give a thunk (a method, more than
// one result, or a parameter or result outside the slice's C scalars, void pointers and pointers to C types; design §6)
// gets none, and its refusal is returned by C name: the route raises it where Go code uses the export's address, which
// is the only use a thunk serves. An export nothing takes the address of is a plain Go function, as it was before
// Phase 5 (P3's SHOULD-FIX 1 on e3041c7e1e: an eager refusal refused packages master converts).
func cgoExportsOf(typesFile *ast.File, info *types.Info) ([]cgoExport, map[string]string) {
	var exports []cgoExport
	refusals := map[string]string{}

	if typesFile == nil {
		return nil, refusals
	}

	for _, decl := range typesFile.Decls {
		funcDecl, ok := decl.(*ast.FuncDecl)

		if !ok || !strings.HasPrefix(funcDecl.Name.Name, cgoExportPrefix) {
			continue
		}

		export, err := cgoExportOf(funcDecl, info)

		if err != nil {
			// A wrapper with no symbol line is filed under "", which the route refuses at once: no use could match
			// it, and it means cmd/cgo's output changed shape (P3's NIT 2 on 23a952384b).
			refusals[cgoExportName(funcDecl)] = err.Error()
			continue
		}

		exports = append(exports, export)
	}

	return exports, refusals
}

// cgoExportName is the C symbol a wrapper defines (its //go:cgo_export_dynamic line), or "" when it carries none.
func cgoExportName(funcDecl *ast.FuncDecl) string {
	if funcDecl.Doc != nil {
		for _, comment := range funcDecl.Doc.List {
			if name, found := strings.CutPrefix(comment.Text, cgoExportDirective); found {
				return strings.TrimSpace(name)
			}
		}
	}

	return ""
}

// cgoExportOf reads one wrapper.
func cgoExportOf(funcDecl *ast.FuncDecl, info *types.Info) (cgoExport, error) {
	cName := cgoExportName(funcDecl)

	if cName == "" {
		return cgoExport{}, fmt.Errorf("cgo: cmd/cgo's export wrapper %s carries no %s line, so go2cs cannot tell which C symbol it defines", funcDecl.Name.Name, strings.TrimSpace(cgoExportDirective))
	}

	export := cgoExport{cName: cName, position: funcDecl.Pos()}

	// The body is one statement: `a.r0 = f(a.p0, …)`, or `f(a.p0, …)` for a function with no result. For a result that
	// can hold a pointer cmd/cgo adds `_cgoCheckResult(a.r0)` (cmd/cgo/out.go); it is read past here, and the result
	// itself is refused at r0 below.
	if funcDecl.Body != nil && len(funcDecl.Body.List) == 2 && cgoIsCheckResult(funcDecl.Body.List[1]) {
		funcDecl = &ast.FuncDecl{Doc: funcDecl.Doc, Name: funcDecl.Name, Type: funcDecl.Type, Body: &ast.BlockStmt{List: funcDecl.Body.List[:1]}}
	}

	if funcDecl.Body == nil || len(funcDecl.Body.List) != 1 {
		return cgoExport{}, fmt.Errorf("cgo: //export %s: cmd/cgo's wrapper is not one call, a shape go2cs does not read", cName)
	}

	var call *ast.CallExpr

	switch statement := funcDecl.Body.List[0].(type) {
	case *ast.ExprStmt:
		call, _ = statement.X.(*ast.CallExpr)
	case *ast.AssignStmt:
		if len(statement.Lhs) != 1 || len(statement.Rhs) != 1 {
			return cgoExport{}, fmt.Errorf("cgo: //export %s returns more than one result, which C receives as a struct; go2cs does not export that yet", cName)
		}

		call, _ = statement.Rhs[0].(*ast.CallExpr)
	}

	if call == nil {
		return cgoExport{}, fmt.Errorf("cgo: //export %s: cmd/cgo's wrapper is not one call, a shape go2cs does not read", cName)
	}

	callee, ok := call.Fun.(*ast.Ident)

	if !ok {
		return cgoExport{}, fmt.Errorf("cgo: //export %s is a method, which go2cs does not export yet", cName)
	}

	export.goName = callee.Name

	function, ok := info.Defs[funcDecl.Name].(*types.Func)

	if !ok {
		return cgoExport{}, fmt.Errorf("cgo: //export %s: cmd/cgo's wrapper has no type information", cName)
	}

	signature := function.Type().(*types.Signature)

	if signature.Params().Len() != 1 {
		return cgoExport{}, fmt.Errorf("cgo: //export %s: cmd/cgo's wrapper does not take one argument block, a shape go2cs does not read", cName)
	}

	pointer, ok := types.Unalias(signature.Params().At(0).Type()).(*types.Pointer)
	var block *types.Struct

	if ok {
		block, _ = pointer.Elem().Underlying().(*types.Struct)
	}

	if block == nil {
		return cgoExport{}, fmt.Errorf("cgo: //export %s: cmd/cgo's wrapper does not take a pointer to an argument block, a shape go2cs does not read", cName)
	}

	for i := 0; i < block.NumFields(); i++ {
		field := block.Field(i)

		switch name := field.Name(); {
		case name == "_":
			// Padding.
		case strings.HasPrefix(name, "p"):
			param, err := cgoExportParamOf(cName, len(export.params)+1, field.Type())

			if err != nil {
				return cgoExport{}, err
			}

			export.params = append(export.params, param)
		case name == "r0":
			scalar, err := cgoScalarOf(cName, "result", field.Type())

			if err != nil || scalar.isVoid {
				return cgoExport{}, fmt.Errorf("cgo: //export %s returns %s, which is not a C scalar; go2cs exports a scalar result only (a Go pointer result is cgo's own refusal)", cName, field.Type())
			}

			export.result = &scalar
		default:
			return cgoExport{}, fmt.Errorf("cgo: //export %s: cmd/cgo's argument block has a field %s, a shape go2cs does not read", cName, name)
		}
	}

	if len(call.Args) != len(export.params) {
		return cgoExport{}, fmt.Errorf("cgo: //export %s: cmd/cgo's wrapper passes %d arguments for %d parameters, a shape go2cs does not read", cName, len(call.Args), len(export.params))
	}

	return export, nil
}

// cgoIsCheckResult reports whether a statement is cmd/cgo's `_cgoCheckResult(…)` call.
func cgoIsCheckResult(statement ast.Stmt) bool {
	expression, ok := statement.(*ast.ExprStmt)

	if !ok {
		return false
	}

	call, ok := expression.X.(*ast.CallExpr)

	if !ok {
		return false
	}

	callee, ok := call.Fun.(*ast.Ident)

	return ok && callee.Name == "_cgoCheckResult"
}

// cgoExportParamOf reads one parameter of an export: a C scalar, a void pointer, or a pointer to a C struct or scalar.
func cgoExportParamOf(cName string, index int, t types.Type) (cgoExportParam, error) {
	role := fmt.Sprintf("parameter %d", index)

	if cgoIsVoidPointer(t) {
		return cgoExportParam{void: true}, nil
	}

	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		if named := cgoStructOf(pointer.Elem()); named != nil {
			return cgoExportParam{pointee: cgoGoSideName(named)}, nil
		}

		// A pointer to a pointer to a C struct is C memory holding C pointers: go-sqlite3's callbackTrampoline and
		// stepTrampoline take argv **C.sqlite3_value and read it as an array of argc C pointers. It crosses as a native
		// box over C's first word (the pointee ж<S>), so unsafe.Pointer(argv) is C's address again and the array view
		// over it reads C's pointers in place (COORD's ruling of 2026-11-29T05:01:51Z, cut (a)).
		if inner, ok := types.Unalias(pointer.Elem()).(*types.Pointer); ok {
			if named := cgoStructOf(inner.Elem()); named != nil {
				return cgoExportParam{pointee: "\u0436<" + cgoGoSideName(named) + ">"}, nil
			}
		}

		if scalar, err := cgoScalarOf(cName, role, pointer.Elem()); err == nil && !scalar.isVoid {
			return cgoExportParam{pointee: scalar.goSide}, nil
		}
	}

	if scalar, err := cgoScalarOf(cName, role, t); err == nil && !scalar.isVoid {
		return cgoExportParam{scalar: &scalar}, nil
	}

	return cgoExportParam{}, fmt.Errorf("cgo: //export %s's %s is %s, which go2cs does not take from C in an export yet (a C scalar, a void pointer, a pointer to a C type, or a pointer to a pointer to a C struct)", cName, role, t)
}

// nativeType is the parameter's C# type in the thunk's native signature.
func (param cgoExportParam) nativeType() string {
	if param.scalar != nil {
		return param.scalar.primitive
	}

	return "nint"
}

// goArgument is the expression that hands the native value p to the Go function.
func (param cgoExportParam) goArgument(p string) string {
	switch {
	case param.scalar != nil:
		return param.scalar.fromPrimitive(p)
	case param.void:
		return fmt.Sprintf("new %s((uintptr)(nuint)%s)", cgoVoidPointerType, p)
	default:
		return fmt.Sprintf("global::go.golib.GoCgoArgs.PointerMemberBack<%s>((nuint)%s, null, 0)", param.pointee, p)
	}
}

// cgoExportThunk is the export's [UnmanagedCallersOnly] thunk (design §3): the same-thread check and the short-circuit
// of a C call that holds a recorded panic (GoCgoCallback.Enter), the arguments from C, the Go function, and
// every exception it throws recorded for the C call, which GoNativeCall.Exit rethrows when that call returns (the
// owner's OQ-1 ruling, option (ii)). C gets the result's zero value after a panic.
func cgoExportThunk(export cgoExport, packageClass string) string {
	const golib = "global::go.golib.GoCgoCallback."
	const runtime = "global::go.runtime_package."

	var text strings.Builder

	result := "void"

	if export.result != nil {
		result = export.result.primitive
	}

	params := make([]string, len(export.params))
	args := make([]string, len(export.params))

	for i, param := range export.params {
		params[i] = fmt.Sprintf("%s p%d", param.nativeType(), i)
		args[i] = param.goArgument(fmt.Sprintf("p%d", i))
	}

	// The bindings file is in the package's own namespace, so the package class is named bare: a package's namespace
	// follows its module path, never only go.
	call := fmt.Sprintf("%s.%s(%s)", packageClass, getSanitizedFunctionName(export.goName), strings.Join(args, ", "))

	fmt.Fprintf(&text, "    // //export %s: the native entry point C calls (cgo Phase 5, E1).\n", export.cName)
	text.WriteString("    [global::System.Runtime.InteropServices.UnmanagedCallersOnly(CallConvs = new[] { typeof(global::System.Runtime.CompilerServices.CallConvCdecl) })]\n")
	fmt.Fprintf(&text, "    internal static %s %s%sexport(%s)\n    {\n", result, export.cName, cgoMirrorSuffix, strings.Join(params, ", "))

	// The crossing is the runtime family's (cgocallbackg's exitsyscall and reentersyscall): the seam's ReenterManaged
	// and ReturnToNative around the goroutine's _Gsyscall <-> _Grunning move, so a C call inside the callback enters
	// the system call again from _Grunning.
	if export.result == nil {
		fmt.Fprintf(&text, "        if (!%sEnter(%q))\n            return;\n\n", golib, export.cName)
	} else {
		fmt.Fprintf(&text, "        if (!%sEnter(%q))\n            return default;\n\n", golib, export.cName)
	}

	fmt.Fprintf(&text, "        %sGoCallbackCrossing crossing = default;\n\n", runtime)
	text.WriteString("        try\n        {\n")
	fmt.Fprintf(&text, "            crossing = %ssyscallCallbackEnter();\n", runtime)
	text.WriteString("        }\n        catch (global::System.Exception e)\n        {\n")
	fmt.Fprintf(&text, "            %sCrossingFailed(%q, e);\n        }\n", golib, export.cName)

	if export.result == nil {
		text.WriteString("\n        try\n        {\n")
		fmt.Fprintf(&text, "            %s;\n", call)
	} else {
		fmt.Fprintf(&text, "        %s r = default;\n\n", result)
		text.WriteString("        try\n        {\n")
		fmt.Fprintf(&text, "            r = %s;\n", export.result.toPrimitive(call))
	}

	text.WriteString("        }\n        catch (global::System.Exception e)\n        {\n")
	fmt.Fprintf(&text, "            %sPanicked(e);\n        }\n\n", golib)
	text.WriteString("        try\n        {\n")
	fmt.Fprintf(&text, "            %ssyscallCallbackExit(crossing);\n", runtime)
	text.WriteString("        }\n        catch (global::System.Exception e)\n        {\n")
	fmt.Fprintf(&text, "            %sCrossingFailed(%q, e);\n        }\n", golib, export.cName)

	if export.result != nil {
		text.WriteString("\n        return r;\n")
	}

	text.WriteString("    }\n")

	return text.String()
}

// cgoExportFuncValue is E2's member: the thunk's address, as the unsafe.Pointer cmd/cgo declares _Cfpvar_fp_f to be.
func cgoExportFuncValue(export cgoExport) string {
	slots := make([]string, 0, len(export.params)+1)

	for _, param := range export.params {
		slots = append(slots, param.nativeType())
	}

	if export.result != nil {
		slots = append(slots, export.result.primitive)
	} else {
		slots = append(slots, "void")
	}

	return fmt.Sprintf("    // C.%s used as a value: the address of its thunk (cgo Phase 5, E2).\n    internal static %s %s%s => new((uintptr)(nuint)(nint)(delegate* unmanaged[Cdecl]<%s>)&%s%sexport);\n",
		export.cName, cgoVoidPointerType, export.cName, cgoExportFuncValueSuffix, strings.Join(slots, ", "), export.cName, cgoMirrorSuffix)
}

// cgoPtrMember is cmd/cgo's _Cgo_ptr, the identity it wraps a function value in.
const cgoPtrMember = "    // cmd/cgo's _Cgo_ptr: a C function's address, unchanged (cgo Phase 5, E2).\n    internal static " + cgoVoidPointerType + " _Cgo_ptr(" + cgoVoidPointerType + " ptr) => ptr;\n"
