// diagnosticOutput.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// This file owns how the converter TALKS — to the person running it, and to the C# compiler.
//
// Two audiences, two mechanisms. showMessage/showWarning report progress and problems on
// stdout/stderr, in free and Visitor-scoped forms (the latter names the Go file being converted,
// so a warning raised deep in expression conversion is still traceable). addRequiredUsing and
// addMethodPackageNamespaceUsing instead speak to the compiler, recording the `using` directives
// the emitted file needs so a name written into a body actually resolves.
//
// getPrintedNode renders an AST node back to Go source, which is what makes a diagnostic quotable
// ("cannot convert `x[i:j:k]`") instead of abstract.

package main

import (
	"fmt"
	"go/ast"
	"go/printer"
	"go/token"
	"go/types"
	"os"
	"regexp"
	"strings"

	"golang.org/x/tools/go/packages"
)

func (v *Visitor) addRequiredUsing(usingName string) {
	v.requiredUsings.Add(usingName)
}

// addMethodPackageNamespaceUsing ensures the file-local `using <namespace>;` for a cross-package
// method's defining package is emitted, so its C# extension method (`Method(this ж<T>, …)`) is in
// scope at the call site even when the file does not explicitly import that package. Mirrors the
// namespace-using derivation in visitImportSpec's unaliased-import branch; a no-op for the current
// package and for root-namespace (`go`) packages, whose extensions are already visible.
func (v *Visitor) addMethodPackageNamespaceUsing(pkg *types.Package) {
	if namespace, ok := v.methodPackageNamespace(pkg); ok {
		v.addRequiredUsing(namespace)
	}
}

// methodPackageNamespace is the `using <namespace>;` addMethodPackageNamespaceUsing emits for a
// method's defining package, or false when it emits none. Split out so collectMethodNamespaceUsings
// can know, before a file's body is visited, every namespace the body will import this way.
func (v *Visitor) methodPackageNamespace(pkg *types.Package) (string, bool) {
	if pkg == nil || pkg == v.pkg {
		return "", false
	}

	importPath := rootQualifyIfAmbiguous(convertImportPathToNamespace(pkg.Path(), PackageSuffix))

	lastDot := strings.LastIndex(importPath, ".")

	if lastDot == -1 {
		return "", false
	}

	namespace := importPath[:lastDot]

	if len(namespace) > 0 && packageNamespace != fmt.Sprintf("%s.%s", RootNamespace, namespace) {
		return namespace, true
	}

	return "", false
}

func (v *Visitor) getPrintedNode(node ast.Node) string {
	if node == nil {
		return ""
	}

	result := &strings.Builder{}
	printer.Fprint(result, v.fset, node)
	return result.String()
}

// showMessage reports informational progress on stdout, where it stays out of the way of a caller
// that is piping warnings elsewhere.
func showMessage(format string, a ...interface{}) {
	message := fmt.Sprintf(format, a...)
	os.Stdout.WriteString(fmt.Sprintf("INFO: %s\n", message))
}

// showWarning reports a conversion problem on stderr — something the converter worked around or
// could not express, which a reader of the emitted C# needs to know about.
func showWarning(format string, a ...interface{}) {
	message := fmt.Sprintf(format, a...)
	os.Stderr.WriteString(fmt.Sprintf("WARNING: %s\n", message))
}

// showWarning is the Visitor-scoped form: it appends the Go file currently being converted, so a
// warning raised deep in expression conversion still says which source it came from.
func (v *Visitor) showWarning(format string, a ...interface{}) {
	message := fmt.Sprintf(format, a...)
	showWarning("%s in \"%s\"", message, getShortFileName(v.file))
}

// Canonical diagnostics: the converter's failures on its INPUT -- a package that did not load cleanly,
// a source it refuses -- are also printed on stderr in MSBuild's canonical form,
//
//	file(line,col): error GO2CSnnnn: text
//
// so CI logs and editor problem matchers pick them up. Each site keeps the human-readable summary line
// it printed before: the behavioral runner and check-no-regression key on that wording.
//
// This const block is the converter's diagnostic REGISTRY: every GO2CS code the converter prints is declared
// here and nowhere else. Codes are ranged by side:
//
//   - GO2CS0xxx is go2cs-gen's, a diagnostic in the C# build (src/gen/go2cs-gen/GeneratorDiagnostics.cs);
//   - GO2CS1xxx is a package that did not load cleanly, coded by how go/packages classifies the error;
//   - GO2CS2xxx is an input the converter refuses;
//   - GO2CS3xxx is raised in the C# build by go2cs's MSBuild targets (src/core/golib/buildTransitive/go.lib.targets).
//
// Every code has one row in docs/DiagnosticCodes.md. The repoguard test TestGo2csDiagnosticCodeRegistry
// fails by name on a code used but not registered, registered twice, registered outside its side's range,
// or missing its row.
const (
	diagnosticLoadError  = "GO2CS1000"
	diagnosticListError  = "GO2CS1001"
	diagnosticParseError = "GO2CS1002"
	diagnosticTypeError  = "GO2CS1003"
	diagnosticCgoRefused = "GO2CS2001"

	// diagnosticProxyRefused: an instantiation needing a SELF-REFERENTIAL constraint proxy that cannot forward its
	// constraint without breaking Go's aliasing (constraintProxyForwarding.go). Its forwarder panics when reached, so
	// -warn may downgrade it (warnOption.go).
	diagnosticProxyRefused = "GO2CS2002"

	// diagnosticNonSelfProxyRefused: a pointer type argument the NON-self constraint proxy cannot carry with Go's
	// semantics (nonSelfConstraintProxyRefusals.go). Split from GO2CS2002 because its downgraded sites are not loud
	// (most do not compile; a zero value boxed to an interface would be silently wrong), so -warn may not downgrade it.
	diagnosticNonSelfProxyRefused = "GO2CS2005"

	// diagnosticManualTypeReceiverRefused: a conversion to a manual type whose operand is the method's own pointer
	// receiver, which has no box to pass (manualTypeReceiverRefusal.go).
	diagnosticManualTypeReceiverRefused = "GO2CS2003"

	// diagnosticGenericInstantiationRefused: RETIRED, no longer reported. It refused a defined type written over an
	// instantiated generic type (`type Q pair[int]`, `type P[T any] pair[T]`), which now converts (visitTypeSpec.go).
	// The code stays registered so its number is not given to another refusal.
	diagnosticGenericInstantiationRefused = "GO2CS2004"

	// diagnosticSliceWideningRefused: a []*T passed as an element-wise copy to a generic []N parameter whose callee
	// may write the slice, so its writes would reach the copy and not the caller (sliceWideningWriteRefusals.go).
	diagnosticSliceWideningRefused = "GO2CS2006"

	// diagnosticClosedCarrierRefused: a WARNING. An instantiation of a generic type satisfies a non-generic interface
	// through a closed carrier, in the one shape the carrier does not serve: a type-argument slot (closedCarrier.go). The conversion goes on and the C# build fails there.
	diagnosticClosedCarrierRefused = "GO2CS2007"
	// diagnosticFileDropped: a file the converter failed on (a recovered visitor panic), whose output was not
	// written; the run fails at its end naming each one (droppedFiles.go). -warn may not downgrade it: the loss is
	// not loud.
	diagnosticFileDropped = "GO2CS2008"

	// diagnosticInlineArrayCapped: a struct type the inline-array rule SELECTS (converted whole through unsafe.Pointer by
	// its own package, or forced by -inline-arrays) that a cap, or a closure reaching another package's struct, keeps
	// out. A WARNING (COORD 2026-11-13): the type stays exactly as today (inlineArrayAdmission.go).
	diagnosticInlineArrayCapped = "GO2CS2009"

	// diagnosticInlineArrayMixedPair: a reinterpret chain (*T)(unsafe.Pointer(e)) whose two struct sides both hold
	// arrays and disagree on inline storage. A refusal: the two layouts differ (inlineArrayAdmission.go). Under the
	// automatic rule a local pair agrees by keeping its admitted side out (GO2CS2009) instead.
	diagnosticInlineArrayMixedPair = "GO2CS2010"

	// diagnosticAsmForwardSignatureRefused: a bodyless function asmForwardBodies lists (x/sys/cpu's cpuid, xgetbv)
	// declares another signature than the golib body it forwards to answers (asmForwardBodies.go). The two numbers
	// before it belong to the inline-array seat.
	diagnosticAsmForwardSignatureRefused = "GO2CS2011"
	// diagnosticAsmStubUnforwarded: a WARNING. A bodyless function of a module outside GOROOT that nothing forwards
	// converts to a stub that throws when called; the conversion names each one (asmForwardBodies.go).
	diagnosticAsmStubUnforwarded = "GO2CS2012"
	// diagnosticShapeWitnessRefused: a site the narrow shape witness selects that its current stage cannot place -- a
	// pair needing another package's witness, an instantiation of another package's witness declaration, a method value
	// through a witnessed type parameter, or a witnessed value converted to an interface (shapeWitness.go).
	diagnosticShapeWitnessRefused = "GO2CS2013"

	// diagnosticDeferredMarkerUnresolved: a deferred-marker pass (deferredMarkerOperations.go) could not leave a written
	// file free of markers: the file cannot be read or written back, a marker has no closing sentinel, or a marker's
	// payload does not decode. A refusal: the file would not compile, and the run used to exit 0 over it.
	diagnosticDeferredMarkerUnresolved = "GO2CS2014"

	// diagnosticMarkerGlyphIdentifierRefused: a Go identifier spelled with a marker letter go2cs or go2cs-gen writes
	// into the names it generates (Ꮡ, ᴛ, ˢ, ж, ꞏ...), or a Δ name equal to one go2cs generates in that package. A
	// refusal: such a name can equal a generated one and bind to it silently (markerGlyphRefusal.go).
	diagnosticMarkerGlyphIdentifierRefused = "GO2CS2015"

	// diagnosticForeignUnexportedPromotionRefused: a value converted to an interface whose unexported method it
	// satisfies only through a method promoted from another package, where the adapter cannot call that method: an embed
	// on the way to it is unexported in another package, or its signature names the type parameters of the generic type
	// that declares it (foreignUnexportedPromotionRefusal.go).
	diagnosticForeignUnexportedPromotionRefused = "GO2CS2016"

	// diagnosticCgoOwnFileUnlinked: a WARNING. A source file of the package's own that go's build links is not in the
	// conversion: a C or assembly file when nothing Go uses needs the side library, or a C++, Objective-C, Fortran or
	// .syso file, which the side build never compiles. Code in it that runs on its own (a constructor) does not run
	// (cgo Phase 4b, P3's MUST 2; cgoSideBuild.go, cgoSideUnlinkedWarning).
	diagnosticCgoOwnFileUnlinked = "GO2CS2017"

	// diagnosticComplexConstantComparisonRefused: RETIRED, no longer reported. It refused an untyped constant compared with a
	// type parameter whose constraint admits a complex type and also lists one that is not numeric, which its other lines
	// exclude. The lines are intersected now (constraintTermTypes), so the constant converts. The code stays registered so
	// its number is not given to another refusal.
	diagnosticComplexConstantComparisonRefused = "GO2CS2018"

	// diagnosticArrayTypeArgStructZero: a WARNING. An instantiation of a generic struct that holds a type parameter by
	// value, with an unnamed array type argument there: its zero value holds a length-0 array, since C# keeps an array's
	// length in the value and not in its type (arrayTypeArgZero.go).
	diagnosticArrayTypeArgStructZero = "GO2CS2019"

	// diagnosticImportedLiftAmbiguous: an anonymous interface another package spells, with no lift of its own, has more
	// than one public lift among that package's imports: two packages that do not import each other each declare and
	// publish it. Either would compile and type the value as a type the spelling package's code may not use, so the
	// conversion is refused, naming every lift (dynamicTypeOperations.go, transitiveInterfaceLift).
	diagnosticImportedLiftAmbiguous = "GO2CS2020"

	// diagnosticStructLoadCycleRefused: a struct reaches itself by value through another struct and a generic struct
	// (golib's slice, array, map or channel, or a generic struct of the package's own). .NET's type loader refuses such a
	// value type with a TypeLoadException naming no reason, so the package would fail the first time it loads; the
	// conversion is refused instead, naming the cycle and the field that closes it (structLoadCycleRefusal.go).
	diagnosticStructLoadCycleRefused = "GO2CS2021"

	// diagnosticGenericNamedPointerRefused: a generic named pointer type (`type G[T any] *T`), or a defined type over an
	// instantiation of one. Its pointer struct takes no type parameters, so the package would not compile; the
	// conversion is refused, naming the declaration (genericNamedPointerRefusal.go).
	diagnosticGenericNamedPointerRefused = "GO2CS2022"

	// diagnosticDefinedOverAliasTargetRefused: a defined type over another package's alias of a func or struct literal
	// type with a name that package does not export, reached directly, through a dot import or an alias of such an
	// alias, or by an instantiated generic alias. The emitters for those kinds read the literal's syntax, which the
	// converting package cannot write then (definedOverAliasTargetRefusal.go).
	diagnosticDefinedOverAliasTargetRefused = "GO2CS2023"

	// diagnosticGenericDefinedInterfaceRefused: a defined type over a NAMED interface whose `using` alias would need type
	// parameters: a generic defined type (`type Gen[V any] Lookup[string, V]`), or a type declared in a generic function
	// over an interface instantiated with that function's type parameters (genericDefinedInterfaceRefusal.go).
	diagnosticGenericDefinedInterfaceRefused = "GO2CS2024"

	// diagnosticFuncTypeParamRefused: a type parameter whose constraint names a func type (`[F ~func() bool]`,
	// `interface{ func(int) }`, a union with a func term). No C# constraint makes a type parameter callable, so the
	// generic declaration would not compile; the conversion is refused, naming the declaration and its type parameter
	// (funcTypeParamRefusal.go).
	diagnosticFuncTypeParamRefused = "GO2CS2025"

	// diagnosticMethodValuePastPointerRefused: a method value, or a deferred or spawned call, of a value method promoted
	// through a pointer embed past another package's UNEXPORTED embed. Go binds a copy of the value the method is declared
	// on, and the converted code cannot name the unexported embed to take it (methodValuePastPointerRefusal.go).
	diagnosticMethodValuePastPointerRefused = "GO2CS2026"

	// diagnosticUnsafeSlotWriteRefused: a write through `(*unsafe.Pointer)(unsafe.Pointer(p))` whose converted conversion
	// is a box over a copy of p's pointee, so the write would be lost: a slot other than an unnamed pointer, a value other
	// than nil or `unsafe.Pointer(e)` of the slot's type, or a store not in a single assignment (unsafeSlotWrite.go).
	diagnosticUnsafeSlotWriteRefused = "GO2CS2027"

	// diagnosticFuncValueIdentityAnonymousStruct: a WARNING. A generic function taken as a value, through golib's
	// GoFuncValue or as a plain instantiation, with a type argument that mentions an anonymous struct. Each
	// package lifts the struct to its own C# type, so the value taken in two packages is two functions to reflection,
	// where Go reads one (nonSelfConstraintProxyFuncValue.go, reportFuncValueAnonymousStructTypeArgs).
	diagnosticFuncValueIdentityAnonymousStruct = "GO2CS2028"

	// diagnosticHeaderStoreLost: a WARNING. A field of a header struct the package views a slice or string through is
	// stored where no commit follows, through the field's address (`p := &h.Len; *p = n`) or a spelling go2cs-gen gives no
	// property, so the slice or string keeps its value (headerStore.go, reportLostHeaderStores).
	diagnosticHeaderStoreLost = "GO2CS2029"

	// diagnosticForeignPromotionStub: a WARNING. Another package's own type is converted here to an interface whose
	// unexported method the adapter this package gets cannot call, for one of GO2CS2016's reasons, so a call through the
	// conversion does nothing and answers a zero value (foreignPromotionRecord.go, warnForeignPromotionStub).
	diagnosticForeignPromotionStub = "GO2CS2030"

	// diagnosticUnsupportedPackageRefused: a package of a module that converts and cannot run, named with the way out
	// (unsupportedModule.go, unsupportedPackages).
	diagnosticUnsupportedPackageRefused = "GO2CS2031"
)

// diagnosticPositionPattern splits "file:line[:col]". The file part is matched lazily up to the LAST
// line/column pair the anchor allows, so a Windows drive letter ("C:\src\te.go:3:16") stays in it.
var diagnosticPositionPattern = regexp.MustCompile(`^(.+?):(\d+)(?::(\d+))?$`)

var diagnosticLineBreaks = regexp.MustCompile(`\s*[\r\n]+\s*`)

// canonicalDiagnostic formats one error. position is go/packages' or token.Position's spelling,
// "file:line:col", "file:line" or "file"; empty or "-" names no file, and the origin is then the tool.
// A multi-line text is joined onto one line, since a matcher reads one line per diagnostic.
func canonicalDiagnostic(position, code, text string) string {
	return canonicalDiagnosticAs("error", position, code, text)
}

// canonicalDiagnosticAs is canonicalDiagnostic with the severity named: "error", or "warning" for a refusal -warn
// downgraded (warnOption.go). The two lines differ in that one word only, so a matcher reads both.
func canonicalDiagnosticAs(severity, position, code, text string) string {
	// A go.mod-less module-cache release converts from a copy (copyModuleCacheRelease); a user reads the release's own path.
	position, text = remapCopiedPaths(position), remapCopiedPaths(text)
	origin := "go2cs"

	if position != "" && position != "-" {
		origin = position

		if match := diagnosticPositionPattern.FindStringSubmatch(position); match != nil {
			origin = match[1] + "(" + match[2]

			if match[3] != "" {
				origin += "," + match[3]
			}

			origin += ")"
		}
	}

	return fmt.Sprintf("%s: %s %s: %s", origin, severity, code, diagnosticLineBreaks.ReplaceAllString(strings.TrimSpace(text), " "))
}

// positionLess orders two source positions as a reader does: by file, then line, then column. Comparing
// Position.String() spellings is lexical, which puts "f.go:10:1" before "f.go:9:1" and ":3:122" before ":3:85": an
// order that decides emission, or which site a diagnostic names, must not read the digits as text.
func positionLess(a, b token.Position) bool {
	if a.Filename != b.Filename {
		return a.Filename < b.Filename
	}

	if a.Line != b.Line {
		return a.Line < b.Line
	}

	return a.Column < b.Column
}

// reportDiagnostic prints one canonical diagnostic on stderr, without the log package's timestamp,
// which would put text before the origin a matcher anchors on.
func reportDiagnostic(position, code, text string) {
	os.Stderr.WriteString(canonicalDiagnostic(position, code, text) + "\n")
}

// reportWarningDiagnostic prints one canonical WARNING on stderr: a refusal -warn downgraded (warnOption.go).
func reportWarningDiagnostic(position, code, text string) {
	os.Stderr.WriteString(canonicalDiagnosticAs("warning", position, code, text) + "\n")
}

// loadErrorCode is the GO2CS1xxx code for a go/packages error kind.
func loadErrorCode(kind packages.ErrorKind) string {
	switch kind {
	case packages.ListError:
		return diagnosticListError
	case packages.ParseError:
		return diagnosticParseError
	case packages.TypeError:
		return diagnosticTypeError
	default:
		return diagnosticLoadError
	}
}
