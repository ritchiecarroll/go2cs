// asmForwardBodies.go - Gbtc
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
	"go/build"
	"go/token"
	"go/types"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/tools/go/packages"
)

// ASSEMBLY WITH A MANAGED BODY. A third-party module's function implemented in assembly converts to a
// bodyless `partial` declaration whose generated stub throws. Most such functions forward elsewhere
// already (a pure-JMP trampoline, asmTrampolines.go; a linkname pull, funcLinknameForward). The ones
// this table lists hold real machine code, which golib answers with a managed body: x/sys/cpu's
// cpuid and xgetbv, whose init runs in every program importing x/sys/cpu (modernc.org/libc does on
// windows and darwin), so the throwing stub killed that init (sqlite-cs S21,
// docs/phase4/DESIGN-sqlite-cs-funcptr.md sections 2.3 and 3.7).
//
// A row names the package, the function and the Go signature its golib body implements. A listed
// function whose declared signature differs refuses its package (GO2CS2011, refuseAsmForwardSignatures)
// rather than forward a call golib's body does not answer. Rows are added only for a body that runs on
// a host go2cs targets: x/sys/cpu's four arm64 ID-register reads, which it reads only on freebsd, keep
// their stubs, and the conversion names each stub it leaves (GO2CS2012).

// SAME-PACKAGE SIBLINGS. Some assembly has its exact answer in Go in the same package, under another name, and is
// unreachable through any tag: zeebo/xxh3's accum_stubs_arm64.go is gated on the architecture alone and sets
// `hasNEON = true` as a constant, so on linux/arm64 and darwin/arm64 every hash of more than 240 bytes, and every
// Hasher block, calls accumNEON or accumBlockNEON, whose stubs threw. xxh3's own accumScalar and accumBlockScalar
// compute the same accumulators in Go with identical signatures (`ptr` is an alias of unsafe.Pointer), and
// accum_stubs_other.go uses them on every other architecture. A sibling row forwards the stub to such a function.
// The two signatures must be types.Identical; a row whose sibling is absent, or differs, refuses the package
// (GO2CS2011) rather than forward a call the sibling does not answer.

// asmForwardBody is one row: the golib type and member that implement the function, and its signature; or, for a
// sibling row, the same-package Go function that answers it.
type asmForwardBody struct {
	signature string // the Go signature, types only: "func(uint32, uint32) (uint32, uint32, uint32, uint32)"
	alias     string // the C# type holding the body
	member    string // its member
	sibling   string // a sibling row's same-package Go function; alias, member and signature stay empty
}

// asmForwardBodies is keyed by "<package path>.<function>", for modules outside the standard library only: the
// standard library's vendored golang.org/x/sys/cpu is converted std and reached by no banked row. It converts under
// the same import path, so the forward is gated on the package being outside GOROOT (funcAsmBodyForward), not on
// the key.
var asmForwardBodies = map[string]asmForwardBody{
	"golang.org/x/sys/cpu.cpuid": {
		signature: "func(uint32, uint32) (uint32, uint32, uint32, uint32)",
		alias:     "global::go.golib.GoCpu",
		member:    "Cpuid",
	},
	"golang.org/x/sys/cpu.xgetbv": {
		signature: "func() (uint32, uint32)",
		alias:     "global::go.golib.GoCpu",
		member:    "Xgetbv",
	},
	"github.com/zeebo/xxh3.accumNEON":      {sibling: "accumScalar"},
	"github.com/zeebo/xxh3.accumBlockNEON": {sibling: "accumBlockScalar"},
}

// asmCpuInstructionBlocks are the two instructions many modules wrap in a function of their own, copied from
// internal/cpu: the whole body, by its text, whatever the function and its arguments are called. A body that does
// anything more keeps its stub. The rows are x/sys/cpu's.
var asmCpuInstructionBlocks = []struct {
	body *regexp.Regexp
	row  string
}{
	{regexp.MustCompile(`^MOVL \w+\+0\(FP\), AX\nMOVL \w+\+4\(FP\), CX\nCPUID\n` +
		`MOVL AX, \w+\+8\(FP\)\nMOVL BX, \w+\+12\(FP\)\nMOVL CX, \w+\+16\(FP\)\nMOVL DX, \w+\+20\(FP\)\nRET$`), "golang.org/x/sys/cpu.cpuid"},
	{regexp.MustCompile(`^(?:MOVL \$0, CX|XORL CX, CX)\nXGETBV\nMOVL AX, \w+\+0\(FP\)\nMOVL DX, \w+\+4\(FP\)\nRET$`), "golang.org/x/sys/cpu.xgetbv"},
}

// asmCpuInstructionRow answers the golib body for a function of the package at dir whose assembly is one of
// asmCpuInstructionBlocks.
func asmCpuInstructionRow(dir string, name string, options Options) (asmForwardBody, bool) {
	for _, source := range selectedAsmSources(dir, options.targetPlatform, options.buildTags) {
		for _, block := range asmBlocks(source) {
			if block.name != name {
				continue
			}

			for _, known := range asmCpuInstructionBlocks {
				if known.body.MatchString(strings.Join(block.instructions, "\n")) {
					return asmForwardBodies[known.row], true
				}
			}
		}
	}

	return asmForwardBody{}, false
}

// asmForwardSignatureOf spells a signature by its types alone, as asmForwardBodies' rows do.
func asmForwardSignatureOf(signature *types.Signature) string {
	spell := func(tuple *types.Tuple) string {
		parts := make([]string, tuple.Len())

		for i := 0; i < tuple.Len(); i++ {
			parts[i] = types.TypeString(tuple.At(i).Type(), nil)
		}

		return strings.Join(parts, ", ")
	}

	text := "func(" + spell(signature.Params()) + ")"

	switch signature.Results().Len() {
	case 0:
	case 1:
		text += " " + spell(signature.Results())
	default:
		text += " (" + spell(signature.Results()) + ")"
	}

	return text
}

// asmForwardRowOf answers the table's row for a bodyless top-level function of pkgPath, and whether
// the function's declared signature is the row's.
func asmForwardRowOf(funcDecl *ast.FuncDecl, pkgPath string, info *types.Info) (row asmForwardBody, listed bool, matches bool) {
	if funcDecl.Body != nil || funcDecl.Recv != nil || funcDecl.Name == nil {
		return asmForwardBody{}, false, false
	}

	row, listed = asmForwardBodies[pkgPath+"."+funcDecl.Name.Name]

	if !listed {
		return asmForwardBody{}, false, false
	}

	funcObj, ok := info.Defs[funcDecl.Name].(*types.Func)

	if !ok {
		return row, true, false
	}

	if row.sibling != "" {
		sibling, found := asmForwardSiblingOf(funcObj, row.sibling)
		return row, true, found && types.Identical(funcObj.Type(), sibling.Type())
	}

	return row, true, asmForwardSignatureOf(funcObj.Type().(*types.Signature)) == row.signature
}

// asmForwardSiblingOf finds a sibling row's Go function in the package that declares funcObj.
func asmForwardSiblingOf(funcObj *types.Func, name string) (*types.Func, bool) {
	if funcObj.Pkg() == nil {
		return nil, false
	}

	sibling, ok := funcObj.Pkg().Scope().Lookup(name).(*types.Func)

	return sibling, ok
}

// funcAsmBodyForward recognizes a bodyless function asmForwardBodies lists with its row's signature, and
// answers the golib type and member the forwarder calls.
func (v *Visitor) funcAsmBodyForward(funcDecl *ast.FuncDecl) (alias string, targetFunc string, ok bool) {
	// The standard library's vendored x/sys/cpu converts under the module's import path; it keeps its stubs.
	if !currentPackageOutsideGoroot {
		return "", "", false
	}

	row, listed, matches := asmForwardRowOf(funcDecl, currentPackagePath, v.info)

	if !listed && funcDecl.Recv == nil {
		if row, listed = asmCpuInstructionRow(packageSourceDir, funcDecl.Name.Name, v.options); listed {
			funcObj, ok := v.info.Defs[funcDecl.Name].(*types.Func)
			matches = ok && asmForwardSignatureOf(funcObj.Type().(*types.Signature)) == row.signature
		}
	}

	if !listed || !matches {
		return "", "", false
	}

	// A sibling is a member of this package's own class, so the forwarder calls it unqualified (an empty alias).
	if row.sibling != "" {
		return "", getSanitizedFunctionName(row.sibling), true
	}

	return row.alias, row.member, true
}

// asmForwardSiblingRefPositions answers the parameter positions at which the current function's sibling
// takes a `ref` where the stub holds a box. Ref lowering rewrites a non-escaping pointer parameter of an
// unexported function to `ref T` (accumScalar's `accs *[8]u64` becomes `ref array<u64>`), so the two
// signatures are identical in Go but not in C#. The stub keeps its box: it is bodyless, so it is never
// lowered, and its declaration is the partial its callers and go2cs-gen bind to. Only the forward body sees
// both signatures, so the call adapts there, the way ref lowering's own call sites pass a box at a lowered
// position: `ref (p).DerefOrNull()`.
func (v *Visitor) asmForwardSiblingRefPositions() map[int]bool {
	if !currentPackageOutsideGoroot || v.currentFuncDecl == nil {
		return nil
	}

	row, listed, matches := asmForwardRowOf(v.currentFuncDecl, currentPackagePath, v.info)

	if !listed || !matches || row.sibling == "" {
		return nil
	}

	funcObj, ok := v.info.Defs[v.currentFuncDecl.Name].(*types.Func)

	if !ok {
		return nil
	}

	sibling, found := asmForwardSiblingOf(funcObj, row.sibling)

	if !found {
		return nil
	}

	return refLoweredPositionsOf(sibling)
}

// asmForwardSignatureRefusal is the error refuseAsmForwardSignatures returns: one canonical diagnostic per
// listed function whose declared signature is not its row's.
type asmForwardSignatureRefusal struct {
	pkgPath string
	sites   []asmForwardSignatureSite
}

type asmForwardSignatureSite struct {
	position token.Position
	text     string
}

func (refusal *asmForwardSignatureRefusal) Error() string {
	return fmt.Sprintf("package %s declares %d assembly function(s) with another signature than the managed body go2cs forwards it to; see the %s diagnostics",
		refusal.pkgPath, len(refusal.sites), diagnosticAsmForwardSignatureRefused)
}

// report prints each refused function as a canonical diagnostic.
func (refusal *asmForwardSignatureRefusal) report() {
	for _, site := range refusal.sites {
		reportDiagnostic(site.position.String(), diagnosticAsmForwardSignatureRefused, site.text)
	}
}

// refuseAsmForwardSignatures finds every bodyless function asmForwardBodies lists whose declared signature
// differs from its row's. It returns nil when there is none.
func refuseAsmForwardSignatures(pkg *packages.Package) *asmForwardSignatureRefusal {
	// Only a package outside GOROOT forwards (funcAsmBodyForward), so only one can be refused: the standard
	// library's vendored x/sys/cpu shares the module's import path and keeps its stubs.
	if pkg.TypesInfo == nil || pkg.Dir == "" || isPathUnder(pkg.Dir, filepath.Join(build.Default.GOROOT, "src")) {
		return nil
	}

	var refusal *asmForwardSignatureRefusal

	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			funcDecl, ok := decl.(*ast.FuncDecl)

			if !ok {
				continue
			}

			row, listed, matches := asmForwardRowOf(funcDecl, pkg.PkgPath, pkg.TypesInfo)

			if !listed || matches {
				continue
			}

			if refusal == nil {
				refusal = &asmForwardSignatureRefusal{pkgPath: pkg.PkgPath}
			}

			declared := "an unresolved signature"
			funcObj, resolved := pkg.TypesInfo.Defs[funcDecl.Name].(*types.Func)

			if resolved {
				declared = asmForwardSignatureOf(funcObj.Type().(*types.Signature))
			}

			if row.sibling != "" {
				answer := "which this package does not declare"

				if resolved {
					if sibling, found := asmForwardSiblingOf(funcObj, row.sibling); found {
						answer = "which is " + asmForwardSignatureOf(sibling.Type().(*types.Signature))
					}
				}

				refusal.sites = append(refusal.sites, asmForwardSignatureSite{
					position: pkg.Fset.Position(funcDecl.Pos()),
					text: fmt.Sprintf("%s.%s is assembly that go2cs forwards to its same-package sibling %s, %s; this declaration is %s",
						pkg.PkgPath, funcDecl.Name.Name, row.sibling, answer, declared),
				})

				continue
			}

			refusal.sites = append(refusal.sites, asmForwardSignatureSite{
				position: pkg.Fset.Position(funcDecl.Pos()),
				text: fmt.Sprintf("%s.%s is assembly that go2cs forwards to %s.%s, which implements %s; this declaration is %s",
					pkg.PkgPath, funcDecl.Name.Name, strings.TrimPrefix(row.alias, "global::"), row.member, row.signature, declared),
			})
		}
	}

	return refusal
}

// reportAsmStub names a bodyless function of a module outside GOROOT that nothing forwards: it converts to
// a stub that throws when called (GO2CS2012). A program that never calls it is unaffected.
func (v *Visitor) reportAsmStub(funcDecl *ast.FuncDecl) {
	if !currentPackageOutsideGoroot || funcDecl.Name == nil {
		return
	}

	name := funcDecl.Name.Name

	if funcDecl.Recv != nil && len(funcDecl.Recv.List) == 1 {
		name = types.ExprString(funcDecl.Recv.List[0].Type) + "." + name
	}

	recordAsmStub(currentPackagePath, name)

	reportWarningDiagnostic(v.fset.Position(funcDecl.Pos()).String(), diagnosticAsmStubUnforwarded, fmt.Sprintf(
		"%s.%s has no Go body (assembly, or a linkname go2cs does not forward): it converts to a stub that throws NotImplementedException when called",
		currentPackagePath, name))
}

// reportRefusedLinkname names a pull that .NET cannot answer (linknamePullRefusals): it converts to a body that panics with
// the reason, and the warning gives it.
func (v *Visitor) reportRefusedLinkname(funcDecl *ast.FuncDecl, reason string) {
	recordAsmStub(currentPackagePath, funcDecl.Name.Name)

	reportWarningDiagnostic(v.fset.Position(funcDecl.Pos()).String(), diagnosticAsmStubUnforwarded, fmt.Sprintf(
		"%s.%s has no Go body: it converts to a stub that panics when called (%s)", currentPackagePath, funcDecl.Name.Name, reason))
}

// reportRefusedLinknameVar names a variable that pulls one of another type: it converts to a property that panics.
func (v *Visitor) reportRefusedLinknameVar(ident *ast.Ident, reason string) {
	recordAsmStub(currentPackagePath, ident.Name)

	reportWarningDiagnostic(v.fset.Position(ident.Pos()).String(), diagnosticAsmStubUnforwarded, fmt.Sprintf(
		"%s.%s is no variable of its own: it converts to a property that panics when read or written (%s)", currentPackagePath, ident.Name, reason))
}
