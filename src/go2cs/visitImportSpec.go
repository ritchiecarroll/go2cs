// visitImportSpec.go - Gbtc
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
	"go/parser"
	"go/token"
	"go/types"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ritchiecarroll/hashset"
)

// packageQualifiedNameRegex matches a dotted qualified identifier. Segments may contain Unicode
// letters/digits the converter uses in generated names (e.g. Δ, ꓸ, ᴛ) and may carry the C#
// keyword escape (`@internal`) — the `@` must be INSIDE the match, or the root-qualifier below
// splices the prefix between the escape and its segment (`@internal.bisect_package.Writer`
// became `@go.internal.…` — a parse error in internal/godebug's GoImplement attribute).
var packageQualifiedNameRegex = regexp.MustCompile(`@?[\p{L}_][\p{L}\p{N}_]*(?:\.@?[\p{L}_][\p{L}\p{N}_]*)*`)

// rootQualifyScanRegex is packageQualifiedNameRegex with the C# root escape allowed IN FRONT of the
// match, used only by rootQualifySubNamespaceTypeRefs. The base pattern cannot match `::`, so an
// escaped reference reaches a plain scan as its bare inner path and is indistinguishable from an
// unrooted one — which is exactly how a `global::go.…` reference got rooted a second time. Carrying
// the prefix into the match is what lets that arm recognize and skip it; every other consumer of the
// base pattern is unaffected.
var rootQualifyScanRegex = regexp.MustCompile(`(?:global::)?@?[\p{L}_][\p{L}\p{N}_]*(?:\.@?[\p{L}_][\p{L}\p{N}_]*)*`)

// systemCollidingTypeNames are the top-level type names of the C# namespaces that every converted project
// imports as GLOBAL usings: `System` and `System.Numerics` (csproj-template.xml, test-csproj-template.xml).
// Assembly-level records (GoImplement, GoImplicitConv, GoFieldAccess) are emitted at file scope where BOTH
// those usings and `using static go.<pkg>_package;` are in scope, so a BARE reference to a package type of
// one of these names is ambiguous with the framework type (CS0104): internal/profile's `ValueType`,
// internal/runtime/atomic's `Int32`, go-redis v9's `Vector` and gogo/protobuf's `Complex` are measured
// instances. qualifySystemCollidingLocalTypeRefs roots those references at the package class when the
// package declares a type of that name with as many type parameters as the reference has type arguments
// (packageSystemCollidingTypeNames), so the set can err toward inclusion: a generic framework type is listed
// by its name alone, without arity, and the declared type decides the arity a reference must have.
//
// The set is the namespaces' WHOLE public surface, not a sample. It is read from the shared framework's
// assemblies (net10.0), which define every type the reference pack exposes plus three implementation-only
// names (CultureAwareComparer, OrdinalComparer, UnitySerializationHolder). GenTests'
// SystemCollidingTypeNamesTests re-derives it from the framework the tests run on and from the templates'
// usings, and fails on any difference, so a .NET hop that adds a type cannot leave the set silently short.
var systemCollidingTypeNames = hashset.NewHashSet([]string{
	// namespace System
	"AccessViolationException", "Action", "Activator", "AggregateException", "AppContext", "AppDomain",
	"AppDomainSetup", "AppDomainUnloadedException", "ApplicationException", "ApplicationId", "ArgIterator",
	"ArgumentException", "ArgumentNullException", "ArgumentOutOfRangeException", "ArithmeticException", "Array",
	"ArraySegment", "ArrayTypeMismatchException", "AssemblyLoadEventArgs", "AssemblyLoadEventHandler",
	"AsyncCallback", "Attribute", "AttributeTargets", "AttributeUsageAttribute", "BadImageFormatException",
	"Base64FormattingOptions", "BitConverter", "Boolean", "Buffer", "Byte", "CLSCompliantAttribute",
	"CannotUnloadAppDomainException", "Char", "CharEnumerator", "Comparison", "Console",
	"ConsoleCancelEventArgs", "ConsoleCancelEventHandler", "ConsoleColor", "ConsoleKey", "ConsoleKeyInfo",
	"ConsoleModifiers", "ConsoleSpecialKey", "ContextBoundObject", "ContextMarshalException",
	"ContextStaticAttribute", "Convert", "Converter", "CultureAwareComparer", "DBNull",
	"DataMisalignedException", "DateOnly", "DateTime", "DateTimeKind", "DateTimeOffset", "DayOfWeek", "Decimal",
	"Delegate", "DivideByZeroException", "DllNotFoundException", "Double", "DuplicateWaitObjectException",
	"EntryPointNotFoundException", "Enum", "Environment", "EnvironmentVariableTarget", "EventArgs",
	"EventHandler", "Exception", "ExecutionEngineException", "FieldAccessException", "FileStyleUriParser",
	"FlagsAttribute", "FormatException", "FormattableString", "FtpStyleUriParser", "Func", "GC",
	"GCCollectionMode", "GCGenerationInfo", "GCKind", "GCMemoryInfo", "GCNotificationStatus",
	"GenericUriParser", "GenericUriParserOptions", "GopherStyleUriParser", "Guid", "Half", "HashCode",
	"HttpStyleUriParser", "IAsyncDisposable", "IAsyncResult", "ICloneable", "IComparable", "IConvertible",
	"ICustomFormatter", "IDisposable", "IEquatable", "IFormatProvider", "IFormattable", "IObservable",
	"IObserver", "IParsable", "IProgress", "IServiceProvider", "ISpanFormattable", "ISpanParsable",
	"IUtf8SpanFormattable", "IUtf8SpanParsable", "Index", "IndexOutOfRangeException",
	"InsufficientExecutionStackException", "InsufficientMemoryException", "Int128", "Int16", "Int32", "Int64",
	"IntPtr", "InvalidCastException", "InvalidOperationException", "InvalidProgramException",
	"InvalidTimeZoneException", "Lazy", "LdapStyleUriParser", "LoaderOptimization",
	"LoaderOptimizationAttribute", "LocalDataStoreSlot", "MTAThreadAttribute", "MarshalByRefObject", "Math",
	"MathF", "MemberAccessException", "Memory", "MemoryExtensions", "MethodAccessException", "MidpointRounding",
	"MissingFieldException", "MissingMemberException", "MissingMethodException", "ModuleHandle",
	"MulticastDelegate", "MulticastNotSupportedException", "NetPipeStyleUriParser", "NetTcpStyleUriParser",
	"NewsStyleUriParser", "NonSerializedAttribute", "NotFiniteNumberException", "NotImplementedException",
	"NotSupportedException", "NullReferenceException", "Nullable", "Object", "ObjectDisposedException",
	"ObsoleteAttribute", "OperatingSystem", "OperationCanceledException", "OrdinalComparer",
	"OutOfMemoryException", "OverflowException", "ParamArrayAttribute", "PlatformID",
	"PlatformNotSupportedException", "Predicate", "Progress", "Random", "Range", "RankException",
	"ReadOnlyMemory", "ReadOnlySpan", "ResolveEventArgs", "ResolveEventHandler", "RuntimeArgumentHandle",
	"RuntimeFieldHandle", "RuntimeMethodHandle", "RuntimeTypeHandle", "SByte", "STAThreadAttribute",
	"SequencePosition", "SerializableAttribute", "Single", "Span", "StackOverflowException", "String",
	"StringComparer", "StringComparison", "StringNormalizationExtensions", "StringSplitOptions",
	"SystemException", "ThreadStaticAttribute", "TimeOnly", "TimeProvider", "TimeSpan", "TimeZone",
	"TimeZoneInfo", "TimeZoneNotFoundException", "TimeoutException", "Tuple", "TupleExtensions", "Type",
	"TypeAccessException", "TypeCode", "TypeInitializationException", "TypeLoadException",
	"TypeUnloadedException", "TypedReference", "UInt128", "UInt16", "UInt32", "UInt64", "UIntPtr",
	"UnauthorizedAccessException", "UnhandledExceptionEventArgs", "UnhandledExceptionEventHandler",
	"UnitySerializationHolder", "Uri", "UriBuilder", "UriComponents", "UriCreationOptions", "UriFormat",
	"UriFormatException", "UriHostNameType", "UriKind", "UriParser", "UriPartial", "UriTypeConverter",
	"ValueTuple", "ValueType", "Version", "Void", "WeakReference",
	// namespace System.Numerics
	"BigInteger", "BitOperations", "Complex", "IAdditionOperators", "IAdditiveIdentity",
	"IBinaryFloatingPointIeee754", "IBinaryInteger", "IBinaryNumber", "IBitwiseOperators",
	"IComparisonOperators", "IDecrementOperators", "IDivisionOperators", "IEqualityOperators",
	"IExponentialFunctions", "IFloatingPoint", "IFloatingPointConstants", "IFloatingPointIeee754",
	"IHyperbolicFunctions", "IIncrementOperators", "ILogarithmicFunctions", "IMinMaxValue", "IModulusOperators",
	"IMultiplicativeIdentity", "IMultiplyOperators", "INumber", "INumberBase", "IPowerFunctions",
	"IRootFunctions", "IShiftOperators", "ISignedNumber", "ISubtractionOperators", "ITrigonometricFunctions",
	"IUnaryNegationOperators", "IUnaryPlusOperators", "IUnsignedNumber", "Matrix3x2", "Matrix4x4", "Plane",
	"Quaternion", "TotalOrderIeee754Comparer", "Vector", "Vector2", "Vector3", "Vector4",
})

// frameworkRootNamespaces are the namespaces the framework's assemblies declare at the root. At file scope C# finds
// the namespace before a type that a `using static` brings in, so the bare name of a Go type called like one is no
// type there (CS0118): `GoImplement<unix, System>`.
var frameworkRootNamespaces = hashset.NewHashSet([]string{systemNamespaceName, "Microsoft"})

// rootQualifySubNamespaceTypeRefs prefixes the root namespace ("go.") onto package-qualified type
// references that live in a sub-namespace (e.g. image.color_package.ΔRGBA -> go.image.color_package.ΔRGBA).
// Assembly-level GoImplement attributes are emitted before the file's namespace with only `using go;`
// in scope; that directive imports the TYPES of namespace `go` (so a top-level `io_package.Writer`
// resolves unqualified) but NOT its nested namespaces, so a multi-segment package class such as
// `image.color_package` cannot be found and yields CS0246. References whose `_package` class is the
// first segment (single-segment packages such as io/fmt/sort) and references already rooted at "go."
// are returned unchanged, so single-segment GoImplements — every behavioral-test case — emit
// byte-identically (no golden churn).
func rootQualifySubNamespaceTypeRefs(name string) string {
	return rootQualifyScanRegex.ReplaceAllStringFunc(name, func(match string) string {
		// A `global::`-ESCAPED reference is already absolutely qualified — that is the entire point
		// of the escape — so nothing here may re-root it. The scan regex carries the prefix only so
		// this arm can SEE it: packageQualifiedNameRegex cannot match `::`, so an escaped reference
		// used to arrive here as its bare inner path, indistinguishable from an unrooted one.
		//
		// runtime's `-tests` metadata is the measured case. The white-box bridge class arrives as
		// `global::go.runtime_internal_test_package.TestingT`; the inner `go.runtime_internal_test_package`
		// matched, tested as `go.`-prefixed, and asked isStrippedGoPathPackageRef — which walks to its
		// LAST line and answers `packageChildNamespaces["go.go"]`. That is TRUE for runtime's test
		// closure, because it imports `go/token`, so a class that is not a `go/*` package at all was
		// re-rooted to `global::go.go.runtime_internal_test_package.TestingT` and CS0234'd against the
		// real `go.go` namespace those `go/*` imports create. The same file spells the same class
		// correctly one line above, in a `global using static` the escape reaches unmangled.
		//
		// Skipping the escape is the general statement of that, and it is safe in the other direction
		// too: an escaped reference that genuinely names a `go/*` package already carries its full
		// `global::go.go.…` path, so there is nothing left to add.
		if strings.HasPrefix(match, rootEscapePrefix) {
			return match
		}

		if strings.HasPrefix(match, RootNamespace+".") {
			// A go/*-package ref whose root the strip removed (`go.ast_package` for go/ast, whose
			// real namespace is `go.go`) is re-rooted to `go.go.ast_package`; the GoImplement/
			// GoImplicitConv attributes emit at assembly scope, so a bare root prefix resolves (no
			// global:: needed, unlike the in-namespace using aliases). A genuinely-rooted ref is
			// left unchanged. See isStrippedGoPathPackageRef.
			if isStrippedGoPathPackageRef(match) {
				return RootNamespace + "." + match
			}

			return match
		}

		// A leading segment that is an IMPORT ALIAS rather than a package CLASS: the converted
		// sources reach `unsafe.Pointer` through a file-local `using @unsafe = unsafe_package;`, so
		// the rendered reference is `@unsafe.Pointer` — no `_package` segment for the scan below to
		// key on, and no alias in scope at assembly-attribute level, where the record actually
		// lands. It emitted verbatim and CS0246'd on the namespace `unsafe`.
		//
		// Same FILE-LOCAL-ALIAS class the Δ-shadow arm below already handles (`Δio.fs_package` →
		// `go.io.fs_package`), reached through the other spelling: Δ marks an alias renamed around a
		// child-namespace collision, `@` marks one escaped around a C# keyword. Both are devices of
		// the file that declared them and neither survives into an assembly attribute, so both owe
		// the REAL class path.
		//
		// Gated on the package class being one this conversion actually imported, so the rewrite can
		// only ever name a class that exists — an escaped segment that is not an imported package
		// falls through untouched.
		if first, rest, hasRest := strings.Cut(match, "."); hasRest && strings.HasPrefix(first, "@") &&
			!strings.Contains(match, PackageSuffix) {
			if class := strings.TrimPrefix(first, "@") + PackageSuffix; packageQualifiedNamespaces[RootNamespace+"."+class] {
				return RootNamespace + "." + class + "." + rest
			}
		}

		for i, seg := range strings.Split(match, ".") {
			if strings.HasSuffix(seg, PackageSuffix) {
				// Only a sub-namespace package class (not the leading segment) needs rooting.
				if i > 0 {
					// A Δ-renamed import alias (io -> Δio, which collides with the `io` CHILD
					// namespace) is a FILE-LOCAL device; the rooted `go.` path needs the REAL
					// namespace segment — `go.io.fs_package.DirEntry`, not `go.Δio.fs_package…`
					// (CS0234, embed's GoImplement<@file, io/fs.DirEntry> lines). Strip the
					// collision marker from the leading segment.
					if raw, wasShadow := strings.CutPrefix(match, ShadowVarMarker); wasShadow {
						return RootNamespace + "." + raw
					}

					return RootNamespace + "." + match
				}

				break
			}
		}

		return match
	})
}

// stripLocalTypeQualifier rewrites a type reference that names a type compiled into THIS assembly
// through a fully-qualified package class (`go.math.rand.v2.rand_package.PCG`) to the bare local form
// (`PCG`) the owning package's own emission always uses — the assembly-attribute file carries
// `using static <ns>.<pkg>_package;`, so both spellings resolve to the SAME type and the bare one
// is canonical.
//
// The GoImplement/GoImplicitConv record sets are keyed by RENDERED name, so two spellings of one
// resolved pair are two records: under -tests the package-under-test's records arrive BOTH short
// (seeded verbatim from the production package_info.cs by the test-metadata anchor) and fully
// qualified (re-discovered while converting the _test.go variants, where the production package is
// reached through its import path). go2cs-gen then generated the adapter TWICE — GetUniqueHintName
// silently uniquified the second FILE name, so the duplicate TYPE reached the compiler
// (math/rand/v2: CS0102 + CS0111 x5 + CS8646 on rand_package.PCGжSource). Normalizing here makes
// the two records textually identical, so the emitting HashSet collapses them to one. math/rand
// escaped only by luck — its one self-qualified record targets a different interface than any
// short record.
//
// The prefixes considered are the CURRENT package's own class plus testLocalTypePrefixes (the
// package under test, populated only by a -tests conversion). A genuinely FOREIGN reference is
// never stripped: matching a foreign package's record would suppress the LOCAL record its consumer
// needs, which is the mistake documented on implementRecordKey.
func stripLocalTypeQualifier(name string, localTypePrefix string) string {
	prefixes := make([]string, 0, 1+len(testLocalTypePrefixes))

	if localTypePrefix != "" {
		prefixes = append(prefixes, localTypePrefix)
	}

	// Under -tests the package under test compiles into this same assembly, so its class prefix is
	// local too even though the external variant reached it through an import path.
	prefixes = append(prefixes, testLocalTypePrefixes...)

	matched := false

	for _, prefix := range prefixes {
		if strings.Contains(name, prefix+".") {
			matched = true

			// A rooted spelling loses its root with the class: `global::` is no name's prefix on its own.
			name = strings.ReplaceAll(name, "global::"+prefix+".", prefix+".")
		}
	}

	if !matched {
		return name
	}

	return packageQualifiedNameRegex.ReplaceAllStringFunc(name, func(match string) string {
		for _, prefix := range prefixes {
			trimmed, ok := strings.CutPrefix(match, prefix+".")

			// Only a DIRECT member of the local package class is the bare local type; a longer
			// dotted tail is a nested reference this normalization has no business rewriting.
			if ok && !strings.Contains(trimmed, ".") {
				return trimmed
			}
		}

		return match
	})
}

// qualifySystemCollidingLocalTypeRefs roots any BARE (single-segment) type reference whose name is one that a
// System type or a framework namespace also has and the package declares (packageSystemCollidingTypeNames) at packagePrefix (e.g.
// `go.@internal.profile_package`), so it resolves to the LOCAL package type rather than being ambiguous with
// the `using System;`-imported type (CS0104) at the file scope where GoImplement/GoImplicitConv attributes
// are emitted. Dotted references (foreign `pkg_package.Type`, already-rooted `go.…`) are left untouched:
// foreign types are always package-qualified. A bare listed name the package does NOT declare is the
// framework type itself, and stays bare: the converter writes a Go func type as `Action` or `Func<…>`, so a
// generic instantiated over one records `Box<Action>`, and rooting that named nothing (CS0426). So does a
// listed name whose type-argument count differs from the declared type's type-parameter count: beside a
// declared `type Action struct{…}`, `Box[func(string)]` records `Box<Action<@string>>`, and the delegate is
// meant (rooted, `go.main_package.Action<@string>` was CS0308).
func qualifySystemCollidingLocalTypeRefs(name string, packagePrefix string) string {
	if len(packageSystemCollidingTypeNames) == 0 {
		return name
	}

	var result strings.Builder
	last := 0

	for _, span := range packageQualifiedNameRegex.FindAllStringIndex(name, -1) {
		match := name[span[0]:span[1]]

		arities := packageSystemCollidingTypeNames[match]

		if strings.Contains(match, ".") || !slices.Contains(arities, typeArgumentCount(name, span[1])) {
			continue
		}

		result.WriteString(name[last:span[0]])
		result.WriteString(packagePrefix + "." + match)
		last = span[1]
	}

	result.WriteString(name[last:])

	return result.String()
}

// typeArgumentCount returns how many type arguments the C# type reference ending at end carries: the
// top-level commas plus one of a `<…>` that opens at end, or 0 when none does.
func typeArgumentCount(name string, end int) int {
	if end >= len(name) || name[end] != '<' {
		return 0
	}

	count, depth := 1, 0

	for i, char := range name[end:] {
		if opensChannelArrow(name, end+i) {
			continue
		}

		switch char {
		case '<', '(', '[':
			depth++
		case '>', ')', ']':
			depth--

			if depth == 0 {
				return count
			}
		case ',':
			if depth == 1 {
				count++
			}
		}
	}

	return count
}

// packageSystemCollidingTypeNames maps each name of systemCollidingTypeNames and frameworkRootNamespaces that the
// package being converted declares as a package-scope type, with those of the package an external test package tests
// (its package_info.cs carries a `using static` of both), to the type-parameter counts it is declared with; set by
// resetPackageState. A type declared inside a function is lifted under its function's name
// (`localType_Int32` for an `Int32` declared in `localType`), so it never reaches the set's spelling.
var packageSystemCollidingTypeNames map[string][]int

// declaredSystemCollidingTypeNames maps the names in systemCollidingTypeNames and frameworkRootNamespaces that pkg
// declares as defined types to their type-parameter counts. An alias is left out: the converter writes it as a
// global using of its target (`type Action = func()` is `global using Action = System.Action;`), which a bare
// reference already names, and rooting it at the package class named nothing (CS0426).
func declaredSystemCollidingTypeNames(pkg *types.Package) map[string][]int {
	declared := map[string][]int{}

	for _, scope := range packageInfoTypeScopes(pkg) {
		for _, name := range scope.Names() {
			typeName, isType := scope.Lookup(name).(*types.TypeName)

			if !isType || typeName.IsAlias() || !systemCollidingTypeNames.Contains(name) && !frameworkRootNamespaces.Contains(name) {
				continue
			}

			arity := 0

			if named, isNamed := typeName.Type().(*types.Named); isNamed {
				arity = named.TypeParams().Len()
			}

			if !slices.Contains(declared[name], arity) {
				declared[name] = append(declared[name], arity)
			}
		}
	}

	return declared
}

// qualifyBareTypeReferences roots every BARE (dotless) type reference inside name that appears in
// ambiguousNames at qualifier, turning `Buffer` into `io_test_package.Buffer`.
//
// This is the shared body of the two passes above. Both solve the same C# problem from different
// directions: a bare name at the file scope where GoImplement/GoImplicitConv attributes are emitted
// can be ambiguous (CS0104) between the local package type and something a `using` brought in, and
// the cure is the same either way — say which one you mean. They differ only in WHICH names are
// ambiguous and WHAT to qualify them with, so those are the parameters.
//
// A reference that already contains a dot is left alone: it has said where it comes from, and
// re-qualifying it would produce a name that resolves nowhere.
func qualifyBareTypeReferences(name string, ambiguousNames hashset.HashSet[string], qualifier string) string {
	return packageQualifiedNameRegex.ReplaceAllStringFunc(name, func(match string) string {
		if strings.Contains(match, ".") {
			return match
		}

		if ambiguousNames.Contains(match) {
			return qualifier + "." + match
		}

		return match
	})
}

// qualifyAmbiguousTestTypeRefs roots any BARE type reference whose simple name is declared by BOTH
// `-tests` variant classes (testAmbiguousLocalTypeNames) at anchorPrefix — the class the metadata
// file being written anchors to. The merged test metadata carries a `using static` for the package
// under test AND for the external `<pkg>_test` class, so at the file scope where the
// GoImplement/GoImplicitConv attributes sit the bare name is ambiguous between them (CS0104 — gob's
// Point/Vector, declared in codec_test.go and again in example_encdec_test.go /
// example_interface_test.go). Making the reference explicit also states the invariant the B4/B5
// record split already relies on: a bare local name means the file's ANCHOR class.
//
// A no-op outside a `-tests` conversion (the name set is nil), so no other emission changes.
func qualifyAmbiguousTestTypeRefs(name string, anchorPrefix string) string {
	// Bail out before scanning when there is nothing this pass could do. The empty-set case is
	// merely the fast path for every non-`-tests` conversion, but the empty-prefix case is
	// REQUIRED: qualifying with "" would emit a leading dot (".Point") that resolves nowhere.
	if len(testAmbiguousLocalTypeNames) == 0 || anchorPrefix == "" {
		return name
	}

	return qualifyBareTypeReferences(name, testAmbiguousLocalTypeNames, anchorPrefix)
}

func (v *Visitor) visitImportSpec(importSpec *ast.ImportSpec, doc *ast.CommentGroup) {
	v.currentImportPath = strings.Trim(importSpec.Path.Value, "\"")

	// The backstop behind the driver's refusals (refuseSelectedCgoSources), which reject every route
	// that reaches here before any file is written. It fires whatever -cgo says: until a phase gives
	// the flag something typed to emit, an `import "C"` source has no conversion, and the flag used to
	// turn this exit 1 into an exit-0 emission naming a C_package that does not exist (PLAN-cgo-interop
	// OQ-5; the 2026-11-08 re-ground, arm P3').
	if v.currentImportPath == "C" {
		position := v.fset.Position(importSpec.Pos())
		reportDiagnostic(position.String(), diagnosticCgoRefused, `cgo target parsing is not supported (import "C")`)
		log.Fatalf("cgo target parsing is not supported: file \"%s\"", position.Filename)
	}

	// Resolve a GOROOT-vendored import to its on-disk path (see resolveGorootVendoredPath) so
	// the import queue and the imported-alias loader look at the real output location. Gated on
	// the importing FILE living under GOROOT so a user module's own golang.org/x dependency is
	// untouched.
	if goroot := filepath.Clean(build.Default.GOROOT); strings.HasPrefix(filepath.Clean(v.fset.Position(importSpec.Pos()).Filename), goroot+string(filepath.Separator)) {
		v.currentImportPath = resolveGorootVendoredPath(v.currentImportPath)
	}

	v.importQueue.Add(v.currentImportPath)

	// -tests: an EXTERNAL package test (package <name>_test) imports the package under test, but
	// its converted C# compiles INTO the test assembly that RECOMPILES the production sources
	// (TestingInfrastructureRequirements §2.1/§4.2) — the import must bind to that local partial
	// class, never back at the production project. Skip the imported-alias load (the package's
	// types are local here, and its exported metadata is already seeded into package_test_info.cs)
	// and rebind the emitted using target to the local class. The substitution PRECEDES the alias
	// branches below so every form binds identically — including the dot-import form
	// (`. "unicode/utf8"` → `using static <ns>.<name>_package;`) the first-proof package requires.
	isPackageUnderTest := v.options.testPackagePath != "" && v.currentImportPath == v.options.testPackagePath

	if !isPackageUnderTest {
		v.loadImportedTypeAliases(v.currentImportPath)
	}

	importPath := rootQualifyIfAmbiguous(convertImportPathToNamespace(v.currentImportPath, PackageSuffix))

	if isPackageUnderTest {
		// Composed from packageNamespace directly rather than routed through
		// rootQualifyIfAmbiguous, so force the root shadow qualifier explicitly.
		importPath = globalQualifyRooted(fmt.Sprintf("%s.%s", packageNamespace, getSanitizedImport(v.options.testPackageName+PackageSuffix)))
	}

	// The canonical C# alias for this package — what an unaliased import emits and what getAliasQualifiedTypeName's
	// short-form type references (`pkg.Type`) resolve through. Record the import path when THIS import
	// actually emits that canonical alias (an unaliased import, or one explicitly aliased to the same
	// name), so visitFile does not re-emit (and duplicate) it; a blank/dot/renamed import does not emit
	// it, so a foreign type reference from this file still gets the alias supplied (see collectTypePackages).
	canonicalAlias, _ := packageUsingAlias(v.currentImportPath)

	v.writeDocString(v.packageImports, doc, importSpec.Pos())

	if importSpec.Name != nil {
		alias := importSpec.Name.Name

		if alias == "." {
			v.dotImportTargets[v.currentImportPath] = importPath
			v.packageImports.WriteString(fmt.Sprintf("using static %s;", importPath))
		} else if alias == "_" {
			// A BLANK import (`import _ "unsafe"`) emits no `using`: `using _ = <ns>;` would take over
			// C#'s `_` discard for the whole file (CS0118 + CS0029 at runtime tracetime.go's
			// `(w, _) = w.ensure(…)`). The Go line is echoed as a comment instead, with a tail that
			// says what happens to the package's init (blankImportNote; the full reasoning is in
			// docs/ConversionStrategies-Reference/package-conversion.md).
			//
			// A Go trailing comment on the spec (`_ "unsafe" // for linkname`) follows this note on the same line.
			// The note is then a block comment, so Go's comment stays its own `//` comment, not text inside the note.
			note := blankImportNote(importSpec.Path.Value, v.currentImportPath, isPackageUnderTest)

			if importSpec.Comment != nil && v.options.includeComments {
				v.packageImports.WriteString("/* " + note + " */")
			} else {
				v.packageImports.WriteString("// " + note)
			}
		} else {
			if getSanitizedImport(alias) == canonicalAlias {
				v.canonicalAliasImported.Add(v.currentImportPath)
			}

			emittedAlias := getSanitizedImport(importQualifier(alias))
			v.importAliasesEmitted.Add(emittedAlias)
			v.importAliasTargets[emittedAlias] = importPath
			v.importPathAliases[v.currentImportPath] = emittedAlias
			v.packageImports.WriteString(fmt.Sprintf("using %s = %s;", emittedAlias, importPath))
		}
	} else {
		v.canonicalAliasImported.Add(v.currentImportPath)

		// Get package name from the import path, last name after last "."
		importName := importPath
		lastDotIndex := strings.LastIndex(importPath, ".")

		if lastDotIndex != -1 {
			importName = importPath[lastDotIndex+1:]

			namespace := importPath[:lastDotIndex]

			if len(namespace) > 0 && packageNamespace != fmt.Sprintf("%s.%s", RootNamespace, namespace) {
				v.requiredUsings.Add(namespace)
			}
		}

		emittedAlias := getSanitizedImport(importQualifier(strings.TrimSuffix(importName, PackageSuffix)))
		v.importAliasesEmitted.Add(emittedAlias)
		v.importAliasTargets[emittedAlias] = importPath
		v.packageImports.WriteString(fmt.Sprintf("using %s = %s;", emittedAlias, importPath))
	}

	// Go initializes an imported package before the importing package — for EVERY form of import,
	// not only the blank one. The hook that reproduces that is the same in all cases, so it is
	// emitted here, once, rather than in the alias branches (see writeImportInit).
	//
	// The package under test is the one exception, and it is not an exception to Go's rule but to
	// the assembly model: under -tests the external variant's import of the package under test
	// binds to a class compiled into THIS assembly, so there is no separate module constructor to
	// force and `initPackage` would be asked to force the module it is already running inside.
	if !isPackageUnderTest {
		v.writeImportInit(importPath)
	}

	v.writeCommentString(v.packageImports, importSpec.Comment, importSpec.End())
	v.packageImports.WriteString(v.newline)
}

// blankImportNote is the comment a blank import converts to: the Go import line, then what happens to the
// imported package's init. The tail follows writeImportInit's own conditions, so it says "forced" exactly
// when an ImportInitializers hook is emitted for the import.
func blankImportNote(quotedPath, importPath string, isPackageUnderTest bool) string {
	var tail string

	switch {
	case isPackageUnderTest:
		tail = "compiled into this assembly; no hook"
	case noInitPseudoPackages.Contains(importPath) || !packageInitializesTransitively(importPath):
		tail = "nothing to initialize"
	default:
		tail = "init forced in ImportInitializers"
	}

	return fmt.Sprintf("import _ %s (%s)", quotedPath, tail)
}

// noInitPseudoPackages are the Go pseudo-packages the language gives no initialization at all:
// `unsafe` and `builtin` are compiler-provided and have no source to run, and `C` is cgo. An import
// of one (`import _ "unsafe"`, required by every `//go:linkname` file — 67 files of the converted
// standard library) exists to satisfy the Go compiler, never to run an `init`, so forcing its
// converted assembly's module constructor would be a guaranteed no-op. See writeImportInit.
var noInitPseudoPackages = hashset.NewHashSet([]string{"unsafe", "builtin", "C"})

// writeImportInit records the module-initializer hook that forces an IMPORTED package's `init`
// functions to run before the importing package's own.
//
// Go initializes an imported package before the importing package whether or not anything in it is
// ever referenced. A converted Go `init` becomes `[GoInit]`, which csproj-template.xml aliases to
// .NET's [ModuleInitializer] — the right shape and a WEAKER guarantee: a module constructor runs at
// first access to something in ITS OWN module, so an assembly nothing in the program has touched
// yet has not initialized. golib's `initPackage` closes the gap with
// RuntimeHelpers.RunModuleConstructor, which the runtime guarantees runs a module constructor at
// most once.
//
// The hook was emitted for BLANK imports only until 2026-08-26, on the reading that a blank import
// is the case that references nothing and so exists SOLELY for the initialization (`image/png`'s
// `init` calls `image.RegisterFormat`, a `database/sql` driver's calls `sql.Register`,
// `net/http/pprof`'s installs its handlers). That is true of blank imports and says nothing about
// the others: a NAMED import whose package is referenced only from a function body is equally
// untouched at module-initialization time. `log/slog` is the case that made the difference
// observable — its `init` captures `log/internal.DefaultOutput`, which `log`'s `init` installs, and
// with `log` unforced the capture took nil, so the default handler dereferenced nil and killed the
// package's test host outright. The guard is tests/Behavioral/NamedImportInitOrder.
//
// The TRIGGER is "the imported package initializes something transitively"
// (packageInitializesTransitively), which is observationally the same rule as "force every import"
// — running an empty module constructor is a guaranteed no-op, the same reasoning
// noInitPseudoPackages already applies to `unsafe`/`builtin`/`C` — at a fraction of the emission.
//
// ⚠ It is deliberately NOT a read-set heuristic ("force the imports this package's own `init`
// references"). That narrower rule MISSES the very case that motivated the change: slog's `init`
// reads `log/internal.DefaultOutput`, but the package whose `init` WRITES it is `log`. The
// dependency that must be forced is not the one the init statement names.
//
// The hook is emitted at the TOP of the importing file's class body, so it precedes that file's own
// `init` functions — Go's "imported package first" ordering, to the extent one assembly's module
// initializers are ordered at all (Roslyn emits them in compilation file order, then declaration
// order within a file; ACROSS files of one package that order is not something the converter
// states, so an `init` in file B that depends on an import only file A names is still ordered by
// the compiler rather than by us). Exactly ONE hook is emitted per (assembly, imported package): Go
// initializes a package once per program however many files import it, and a .NET module
// constructor likewise runs once per assembly.
//
// csNamespace is the already-root-qualified C# package class the import resolved to — the same
// target an unaliased import's `using` binds — so the emitted `typeof` needs no alias of its own
// (which is what lets the blank form, whose alias Go forbids using, share this emission).
func (v *Visitor) writeImportInit(csNamespace string) {
	if noInitPseudoPackages.Contains(v.currentImportPath) {
		return
	}

	if !packageInitializesTransitively(v.currentImportPath) {
		return
	}

	forcingTarget := csNamespace

	if v.forcingTargetShadowed(csNamespace) {
		forcingTarget = globalQualifyForcingTarget(csNamespace)
	}

	// The hand-own FENCE that stood here until the relocation, and why it is gone rather than moved.
	// While a hook lived in the importing FILE's class body, a hand-owned file's emission landed in
	// the non-compiled `.cs.auto` review sibling — so it had to SHOW the hook without CLAIMING the
	// package-wide slot, or the slot would be taken by a file that compiles nothing and the import
	// would go unforced. The cost of that fence was the mirror case: a package whose ONLY importer of
	// X is hand-owned had no file left to claim the slot, so X was forced NOWHERE. Censused at the
	// relocation: 14 such hooks across 8 packages, plus two that exist only because somebody wrote
	// them by hand (crypto/internal/boring/bcache, runtime/metrics). With the hook in the metadata
	// file the question does not arise — there is no file to claim, the package's import set is the
	// union of every file's including the hand-owned ones, and every one of those imports is already
	// a ProjectReference, so nothing here can move the project graph.
	packageLock.Lock()
	defer packageLock.Unlock()

	if packageImportForces.Contains(v.currentImportPath) {
		return
	}

	packageImportForces.Add(v.currentImportPath)
	packageImportInits[v.currentImportPath] = forcingTarget
}

// forcingTargetShadowed reports whether the emitted `typeof(<ns>)` of a forcing hook would bind its
// LEADING segment to a nested type of the class the hook is written into, rather than to the
// namespace it names.
//
// This is the one emission that puts a raw namespace-qualified path inside a CLASS BODY. Every
// other cross-package reference the converter emits goes through a file-scoped `using` alias, and a
// using DIRECTIVE is resolved at namespace scope, where class members are not in play — which is
// why `using palette = image.color.palette_package;` resolves while `typeof(image.color.palette_package)`
// five lines below it does NOT. C# resolves the leading identifier of a namespace-or-type-name by
// searching the enclosing type declarations OUTWARD FIRST, so a nested type named `image` occludes
// the `go.image` namespace for the whole class body.
//
// The sighting: Go's own image_test.go declares a test-local `type image interface{…}`, emitted as a
// nested `[GoType] internal partial interface image` of `image_internal_test_package`; the same
// class's forcing hooks for `image/color` and `image/color/palette` then failed to compile with
// CS0426 ("the type name 'color' does not exist in the type 'image_internal_test_package.image'").
// A Go package may legally declare a type whose name matches the first path segment of a package it
// imports, so the PRODUCTION emission has the same exposure — `type sync struct{}` alongside
// `import "sync/atomic"` breaks identically, which is what tests/Behavioral/ImportSegmentTypeShadow
// pins. Nothing in the converted standard library declares such a type today (it compiles, and this
// collision is a hard error), so the guard costs the corpus nothing and covers the class rather than
// the instance.
//
// Only a TYPE occludes: `typeof(a.b)` is a namespace-or-type-name, and that lookup considers types
// and namespaces alone, so a same-named func/var/const is irrelevant. A TEST type occludes only a hook
// written into its own class — packageScopeClassName answers which class declares a package-level
// object — so it does not qualify a production hook, keeping the `-stdlib` and `-tests` emissions of
// the production files identical. A PRODUCTION type occludes a hook in every unit (see the body).
//
// SINCE THE RELOCATION the hook is written into the emission unit's metadata file, not into the
// file whose import spec produced it, so `emittedClassName` answers for the hook's HOME class only
// where the two coincide. They coincide for the production unit (every production file emits into
// `<pkg>_package`, which is the class package_info.cs declares) and for the external test variant
// (`<pkg>_test_package`, which is the class package_test_info.cs declares). They do NOT coincide for
// the INTERNAL test variant, whose files emit into the production class while its hooks land in the
// test class — so a test-only import shadowed by a TEST-declared type of the same leading segment
// would be under-qualified there. That case has no instance in the corpus (nothing in the converted
// standard library declares such a type at all, which is why this guard covers the class rather than
// an instance), it is guarded by tests/Behavioral/ImportSegmentTypeShadow, and it fails LOUDLY as
// CS0426 rather than silently if it ever arises. Stated rather than papered over with a conservative
// qualification, which would make the production files' `-stdlib` and `-tests` emissions differ —
// the property this check exists to preserve.
func (v *Visitor) forcingTargetShadowed(csNamespace string) bool {
	if strings.HasPrefix(csNamespace, "global::") || v.pkg == nil || v.emittedClassName == "" {
		return false
	}

	leadSegment := csNamespace

	if dot := strings.Index(csNamespace, "."); dot != -1 {
		leadSegment = csNamespace[:dot]
	}

	// A PRODUCTION type occludes a hook in every unit, the test variants' included: once a metadata file
	// carries method forwarders, insertForwarderAliasDirectives repeats its `using static <pkg>_package;`
	// lines inside the namespace declaration, and C# searches a namespace declaration's own usings before
	// the enclosing namespace's members, so the production class's nested type wins over `go.<segment>`
	// (net/url: `type encoding` against the internal tests' hook for encoding/json, CS0426). A TEST type
	// still occludes only in its own class, so the production files' `-stdlib` and `-tests` emissions stay
	// identical. The external variant is a package of its own, so its production package's scope is read
	// from its imports.
	if v.typeNamedInScope(v.pkg.Scope(), leadSegment, func(object types.Object) bool {
		return !v.declaredInTestFile(object) || v.packageScopeClassName(object) == v.emittedClassName
	}) {
		return true
	}

	if v.options.testExternalVariant && v.options.testProductionPath != "" {
		for _, imported := range v.pkg.Imports() {
			if imported.Path() == v.options.testProductionPath {
				return v.typeNamedInScope(imported.Scope(), leadSegment, func(object types.Object) bool {
					return !v.declaredInTestFile(object)
				})
			}
		}
	}

	return false
}

// typeNamedInScope reports whether scope declares a type whose emitted name is leadSegment and occludes
// says it shadows. The emitted C# name is the sanitized form of the Go identifier (`internal` ->
// `@internal`), so the comparison is against the sanitized spelling rather than an unmade escape.
func (v *Visitor) typeNamedInScope(scope *types.Scope, leadSegment string, occludes func(types.Object) bool) bool {
	for _, name := range scope.Names() {
		object := scope.Lookup(name)

		if _, isType := object.(*types.TypeName); !isType {
			continue
		}

		if getSanitizedIdentifier(name) != leadSegment {
			continue
		}

		return occludes(object)
	}

	return false
}

// globalQualifyForcingTarget makes a forcing hook's `typeof` target absolute, so no name declared in
// the enclosing class can occlude it. `global::` is what makes it collision-PROOF rather than merely
// collision-avoiding: it restarts lookup at the global namespace, skipping the enclosing types and
// namespaces entirely.
//
// The rooting itself mirrors rootQualifyIfAmbiguous's own first branch — a go/*-package reference
// whose root the redundant-root strip removed (`go.ast_package`, whose real namespace is `go.go`)
// re-roots to `go.go.ast_package`, while a genuinely rooted path is prefixed as it stands — with the
// ambiguity GATE removed, since the caller has already decided the reference is occluded.
func globalQualifyForcingTarget(ns string) string {
	if strings.HasPrefix(ns, "global::") {
		return ns
	}

	if strings.HasPrefix(ns, RootNamespace+".") {
		if isStrippedGoPathPackageRef(ns) {
			return "global::" + RootNamespace + "." + ns
		}

		return "global::" + ns
	}

	return "global::" + RootNamespace + "." + ns
}

// importInitName builds the generated hook method's name from the Go IMPORT PATH — unique by
// construction within the class (one hook per imported package), stable across runs, and readable
// as what it is: `image/png` -> `initᴛᴛimportꓸimageꓸpng`. The doubled temp marker keeps the name
// clear of the relocated-package-var method space (`init<ᴛ><varname>`, initOrderOperations.go) and
// the `import` word clear of PackageTestInitHookMethod (`initᴛᴛtests`). Path segments are reduced
// to C# identifier characters, so a module path's dots and hyphens
// (`github.com/mattn/go-isatty`) cannot break the identifier.
func importInitName(importPath string) string {
	name := strings.Builder{}
	name.WriteString("init" + TempVarMarker + TempVarMarker + "import")

	for _, segment := range strings.Split(importPath, "/") {
		name.WriteString(TypeAliasDot)

		for _, r := range segment {
			// Anything C# will not accept inside an identifier becomes an underscore, so a module
			// path's dots and hyphens survive as a legal (if lossy) name.
			if isIdentifierRune(r) {
				name.WriteRune(r)
			} else {
				name.WriteRune('_')
			}
		}
	}

	return name.String()
}

// goTypeDescriptorRefPattern matches a PACKAGE-QUALIFIED type reference inside a [GoType("…")] descriptor: a
// `_package`-suffixed class path (`time_package.`, `@internal.godebug_package.`, `go.token_package.`) that begins
// at the descriptor's start or right after a descriptor delimiter (`num:`, `[`, `]`, `<`, `(`, `,`, whitespace,
// `*`). A reference already written `global::go.…` never matches: the character before its `go.` is `:`.
var goTypeDescriptorRefPattern = regexp.MustCompile(`(^|num:|[\[\]<(,\s*])((?:@?[\p{L}_][\p{L}\p{N}_]*\.)*@?[\p{L}_][\p{L}\p{N}_]*` + PackageSuffix + `\.)`)

// rootGoTypeDescriptor roots every package-qualified type reference in a [GoType("…")] descriptor at the
// global namespace: `@internal.godebug_package.Setting` -> `global::go.@internal.godebug_package.Setting`.
//
// go2cs-gen writes the descriptor verbatim as a type reference into the generated `<X>.g.cs`, a file inside
// the DECLARING package's namespace. A package-qualified name is written relative to the ROOT namespace, but
// C# binds its first segment inner-to-outer from the declaring namespace, so a sibling namespace of an
// enclosing one captures it: from `go.crypto.@internal.fips140deps` the leading `@internal` of
// `@internal.godebug_package.Setting` binds to `go.crypto.@internal`, not `go.@internal`
// (crypto/internal/fips140deps/godebug, CS0234 x5 at the H5 tree -- H7 red 1, COORD 89c281d32). The generator
// cannot root the string itself: a leading `go.` is ambiguous there (`go.token_package` is go/token under the
// root, not a root-level `token_package`), and only the converter holds the package path. So the rule is taken
// at the writers: a package-qualified descriptor reference is emitted ROOTED, always, at every [GoType] writer,
// whether or not today's corpus shadows it. The -tests bridge already writes this form
// (`[GoType("global::go.net.http_package.ΔHeader")]`) and go2cs-gen already consumes it. Same-package names
// and file-alias forms carry no `_package.` segment and pass through unchanged; the function is idempotent.
func rootGoTypeDescriptor(descriptor string) string {
	// A C type is named by the pseudo-package class first (cgoPseudoPackageMarker: the marker is read without the
	// file's `C` alias), fully qualified, which the rooting below leaves alone. Every marker form passes here: the
	// named and pointer types, and a slice, array, map or chan type defined over a C type (P3's SHOULD-FIX 1 on
	// 7f151c707d, which reached the first two only).
	descriptor = cgoPseudoPackageMarker(descriptor)

	return goTypeDescriptorRefPattern.ReplaceAllString(descriptor, "${1}global::"+RootNamespace+".${2}")
}

// rootQualified prefixes ns with the root namespace, using `global::go.` instead of a bare `go.`
// whenever a `go.go` namespace shadows the root. That happens two ways: the CURRENT package is
// itself a `go/*` stdlib package (go/token, go/ast, go/doc, go/build, … land in
// `namespace go.go.<pkg>`), or ANY `go/*` package appears in the transitive import CLOSURE — its
// referenced assembly makes `go.go` a member of namespace `go`, and C#'s inner-to-outer lookup
// binds the bare leading `go` of a using target to that member from every namespace nested under
// the root, resolving e.g. `go.math` to the nonexistent `go.go.math` (internal/fuzz importing
// go/ast: `using bits = go.math.bits_package;` inside `namespace go.@internal`, CS0234).
// `global::` forces resolution from the global namespace. A package with no `go/*` anywhere in
// its closure keeps the bare `go.` prefix — `global::` there would be needless golden churn.
func rootQualified(ns string) string {
	if rootNamespaceShadowed() {
		return "global::" + RootNamespace + "." + ns
	}

	return RootNamespace + "." + ns
}

// rootNamespaceShadowed reports whether a `go.go` namespace shadows the root in the compilation
// the current file is emitted into — see rootQualified for the two ways that happens.
func rootNamespaceShadowed() bool {
	segs := strings.Split(packageNamespace, ".")

	// A `go` member at ANY enclosing level is the nearer binder, not only one under the root. A module path with a later
	// `go` element emits into a namespace that carries it (github.com/json-iterator/go in `go.github.com.json_iterator.go`,
	// cloud.google.com/go/compute/metadata in `go.cloud.google.com.go.compute`), and C#'s inner-to-outer lookup meets
	// that `go` before the root: `using big = go.math.big_package;` resolved `go.github.com.json_iterator.go.math`
	// (CS0234, the top-module atlas). The own chain answers it directly, every level from segs[1] on.
	for i := 1; i < len(segs); i++ {
		if segs[i] == RootNamespace {
			return true
		}
	}

	// packageChildNamespaces mirrors the transitive import closure's namespace chains (populated by
	// computeImportAliasRenames' pre-pass): a go/* import path contributes the `go.go` key, and a closure package whose
	// path has a `go` element below one of this namespace's levels (`go.github.com.x.go` beside `go.github.com.x.y`)
	// puts a `go` member at that level.
	for prefix := packageNamespace; prefix != ""; {
		if packageChildNamespaces[prefix+"."+RootNamespace] {
			return true
		}

		dot := strings.LastIndex(prefix, ".")

		if dot == -1 {
			break
		}

		prefix = prefix[:dot]
	}

	return false
}

// globalQualifyRooted forces `global::` onto an ALREADY-root-qualified namespace path (`go.…`)
// when a `go.go` namespace shadows the root. rootQualified serves the callers that BUILD a rooted
// path from a bare one; the using-directive targets composed directly from packageNamespace — the
// test project's `using static <ns>.<class>;` anchors and the test host's `using go.testing_runtime;`
// — are already rooted and so bypassed the gate entirely, re-binding their leading `go` to `go.go`
// (math/rand/v2 whose regress_test.go imports go/format: CS0234 on the production class anchor and
// on the host's runtime import). Idempotent, and a no-op with no shadow, so unshadowed packages
// (every behavioral-test case) emit byte-identically.
func globalQualifyRooted(rooted string) string {
	if strings.HasPrefix(rooted, "global::") || !rootNamespaceShadowed() {
		return rooted
	}

	return "global::" + rooted
}

// renderedRootedName finds each rooted name of a rendered type: the type itself, a type argument or a tuple element.
var renderedRootedName = regexp.MustCompile(`(^|[<(,\s])` + RootNamespace + `\.`)

// globalQualifyEveryRooted is globalQualifyRooted for a whole rendered type, whose arguments may be rooted as well,
// `go.lib_package.Lookup<go.@string, nint>`, and which need not be rooted itself, `object`.
func globalQualifyEveryRooted(rendered string) string {
	if !rootNamespaceShadowed() {
		return rendered
	}

	return renderedRootedName.ReplaceAllString(rendered, "${1}global::"+RootNamespace+".")
}

// rootQualifyIfAmbiguous prefixes an imported namespace with the root namespace ("go.") when its
// leading segment also appears in the current package's namespace path. Without this, C# relative
// name resolution binds the leading segment to the closer (current-namespace) match instead of the
// intended root-level one — e.g. a package in `go.runtime.@internal` importing `internal/goarch`
// (namespace `@internal.goarch_package`) resolves `@internal` to `go.runtime.@internal`, not
// `go.@internal` → CS0234. Non-colliding imports (the common case) are returned unchanged, so this
// adds no churn for packages whose namespace does not nest under a colliding segment.
// isStrippedGoPathPackageRef reports whether a "go."-prefixed rendered name is actually a
// go/*-PACKAGE reference whose root was stripped — the leading "go" is the package import path's
// own first segment (go/ast, go/token, go/types → namespace go.go.ast), not the root namespace.
// Such a ref has a "_package" CLASS as the segment RIGHT AFTER "go.". A genuinely root-qualified
// ref (go.go.ast_package, go.io.fs_package) has a non-"_package" segment there, and a LOCAL package
// never renders its own class as "go.<class>_package" (after the root strip it is the bare
// "<class>_package"), so only go/*-package refs match. Used to re-root the go/* refs that
// convertToCSTypeName's redundant-root strip mangled to `go.ast_package` (CS0234/CS0426).
//
// The decision is made against packageChildNamespaces — the CURRENT package's rooted import-closure
// namespaces — not a purely-textual test, because the shapes are AMBIGUOUS: a stripped
// `go.build.constraint_package` (go/build/constraint, whose real namespace is `go.go.build`) looks
// exactly like a correctly-rooted `go.io.fs_package` (io/fs, whose real namespace IS `go.io`). A
// stripped go/* ref's namespace is NOT a real child namespace but becomes one with the root
// prepended (`go.build` ✗ → `go.go.build` ✓; `go` ✗ → `go.go` ✓); a genuinely-rooted ref's namespace
// is already real (`go.io`, `go.go.build`) and is left alone. This handles every go/* nesting depth
// (go/ast, go/build/constraint, …), superseding the earlier "_package immediately after go." shape
// test that only caught the two-segment case.
func isStrippedGoPathPackageRef(goPrefixed string) bool {
	segs := strings.Split(goPrefixed, ".")

	// Namespace = everything up to the first `_package` CLASS segment.
	nsEnd := -1

	for i, seg := range segs {
		if strings.HasSuffix(seg, PackageSuffix) {
			nsEnd = i
			break
		}
	}

	if nsEnd <= 0 {
		return false
	}

	pkgRef := strings.Join(segs[:nsEnd+1], ".")

	if packageQualifiedNamespaces[pkgRef] {
		return false
	}

	if packageQualifiedNamespaces[RootNamespace+"."+pkgRef] {
		return true
	}

	ns := strings.Join(segs[:nsEnd], ".")

	if packageChildNamespaces[ns] {
		return false
	}

	return packageChildNamespaces[RootNamespace+"."+ns]
}

func rootQualifyIfAmbiguous(ns string) string {
	if ns == "" {
		return ns
	}

	if strings.HasPrefix(ns, RootNamespace+".") {
		// A go/*-package namespace whose root the strip removed (`go.token_package` for go/token,
		// whose real namespace is `go.go`) is re-rooted to `go.go.token_package`, and ALWAYS with
		// `global::`: a bare `go.go.<pkg>_package` re-binds its leading `go` to the nearest enclosing
		// `go`, which mis-resolves from a go/*-package's own `go.go.*` namespace AND from any other
		// package under the root `go` (internal/pkgbits' `go.internal.pkgbits` resolved
		// `go.go.constant_package`'s second `go` inside `go.go`, CS0234). rootQualified only forces
		// `global::` when the IMPORTER itself nests `go.go`, so a non-go/* importer of a go/* package
		// was left bare — force it here. A genuinely-rooted ref is returned unchanged.
		if isStrippedGoPathPackageRef(ns) {
			return "global::" + RootNamespace + "." + ns
		}

		return ns
	}

	firstSeg := ns

	if dot := strings.Index(ns, "."); dot != -1 {
		firstSeg = ns[:dot]
	}

	// A relative target ALSO mis-binds when its leading segment is bound as a using-alias by a
	// same-package import — a sub-package import (`io/fs` → `io.fs_package`) whose parent (`io`) is
	// also imported (`using io = io_package;`) would otherwise bind `io` to that TYPE alias and
	// resolve `io.fs_package` to the nonexistent nested type `io_package.fs_package` (CS0426);
	// `go.io.fs_package` makes `io` resolve as the child namespace it was meant to be. A single-segment
	// namespace (`io_package`) has no leading qualifier to shadow, so this applies only to multi-segment
	// (sub-package) targets.
	if firstSeg != ns && packageImportLeadingSegments[firstSeg] {
		return rootQualified(ns)
	}

	for _, seg := range strings.Split(packageNamespace, ".") {
		if seg != RootNamespace && seg == firstSeg {
			return rootQualified(ns)
		}
	}

	// A relative alias target ALSO mis-binds when its first segment names a CHILD namespace of
	// the current namespace — contributed by the transitive reference closure, not the current
	// namespace's own path: runtime/metrics (namespace go.runtime) importing internal/godebugs
	// emitted `using godebugs = @internal.godebugs_package;`, but runtime.csproj's own
	// runtime/internal/* references put go.runtime.@internal in the compilation, so C#'s
	// inner-to-outer lookup binds `@internal` there (CS0234). packageChildNamespaces (the
	// CS0576 Δ-alias machinery) already mirrors that closure; walk every enclosing-namespace
	// prefix above the root, since any level can shadow the intended go.<firstSeg>.
	// ...and it mis-binds the same way when the nearer thing is a CLASS rather than a namespace,
	// which is the SINGLE-SEGMENT case the leading-segment rule above explicitly excludes. That
	// exclusion is right about what it says — a one-segment target has no leading qualifier to
	// shadow — and it does not cover the target CLASS ITSELF being shadowed by a nearer class of the
	// same simple name.
	//
	// internal/singleflight (namespace go.@internal) emits `using sync = sync_package;` for the ROOT
	// sync. At go1.23.12 that is the only class of that name and it binds correctly; go1.24 adds
	// internal/sync, so `go.@internal.sync_package` enters the closure, C#'s inner-to-outer lookup
	// finds it FIRST, and the alias silently rebinds to a class with no Once and no WaitGroup. The
	// same shape reaches go.@internal.syscall and go.@internal.trace.
	//
	// packageQualifiedNamespaces is the CLASS half of the map pair packageChildNamespaces is the
	// NAMESPACE half of — both are built from the same closure, one segment apart — so the two
	// questions are asked together here rather than in two places that could answer differently.
	// It fires only when a nearer class of that exact name is really in the closure, so a corpus
	// with one class of the name (every 1.23.12 package) emits exactly as before.
	prefix := packageNamespace

	for prefix != "" && prefix != RootNamespace {
		if packageChildNamespaces[prefix+"."+firstSeg] || packageQualifiedNamespaces[prefix+"."+firstSeg] {
			return rootQualified(ns)
		}

		if dot := strings.LastIndex(prefix, "."); dot != -1 {
			prefix = prefix[:dot]
		} else {
			break
		}
	}

	return ns
}

// qualifyPackageReference is rootQualifyIfAmbiguous for a package reference emitted INTO this
// file's body, where one more binder applies: the file's own `using <namespace>;` directives.
//
// C# looks a simple name up level by level from the file's namespace outward, and at each level it
// consults that namespace's MEMBERS first and then the using directives declared there. A file-scoped
// `namespace go.runtime;` whose body carries `using @internal;` therefore finds the converted
// internal/sync's `go.@internal.sync_package` BEFORE the root `go.sync_package` it meant: runtime/pprof's
// embedded `sync.Mutex` compiled as internal/sync's Mutex, and net/http's test sources the same way
// through `using global::go.@internal;` (go1.24 added internal/sync). Nothing reported it -- both types
// are named Mutex and both lock.
//
// Only a SINGLE-SEGMENT class reference is exposed: a using imports a namespace's TYPES, never its
// nested namespaces, so `text.tabwriter_package` cannot be captured this way. A class the file's own
// namespace declares is found before any using, and rootQualifyIfAmbiguous already answers the
// enclosing-namespace shadows. A using-alias TARGET is resolved as if the file had no usings at all,
// which is why packageUsingAlias and the import alias keep calling rootQualifyIfAmbiguous directly.
func (v *Visitor) qualifyPackageReference(ns string) string {
	if qualified := rootQualifyIfAmbiguous(ns); qualified != ns {
		return qualified
	}

	firstSeg := ns

	if dot := strings.Index(ns, "."); dot != -1 {
		firstSeg = ns[:dot]
	}

	// A sub-package reference (`os.exec_package`) whose leading segment is the alias of a package the
	// file reaches only TRANSITIVELY: visitFile supplies `using os = os_package;` for a foreign type the
	// file names without importing its package, and C# binds the leading `os` to that TYPE alias
	// (CS0426, k8s.io/utils exec's `ж<os.exec_package.ExitError>`). packageImportLeadingSegments holds
	// only the DIRECT imports' aliases, since it is package-wide and a transitive alias is per file.
	if firstSeg != ns && v.transitiveAliases.Contains(firstSeg) {
		return rootQualified(ns)
	}

	if !strings.HasSuffix(firstSeg, PackageSuffix) || packageQualifiedNamespaces[packageNamespace+"."+firstSeg] {
		return ns
	}

	for _, usings := range []hashset.HashSet[string]{v.requiredUsings, v.methodNamespaceUsings} {
		for using := range usings {
			if namespace, ok := resolveUsingNamespace(using); ok && packageQualifiedNamespaces[namespace+"."+firstSeg] {
				return rootQualified(ns)
			}
		}
	}

	return ns
}

// qualifyPackageReferences roots every sub-package class reference (`net.url_package.URL`) in a C# type
// name, at any depth, whose leading segment a using alias of this file or a nearer namespace captures. etcd's client
// transport imports net and net/http but not net/url, and boxes a url.URL it copies from req.URL: with
// `using net = net_package;` in the file, `heap<net.url_package.URL>` names a type inside that class (CS0426). In
// sigs.k8s.io/gateway-api, `k8s.io.client_go.gentype_package` begins at the `k8s` of its own `go.sigs.k8s.io` (CS0234).
// A reference nothing captures is left as it is, and so is a class that the root does not declare under the
// name written: a vendored package names its sibling `golang.org.x.crypto.cryptobyte.asn1_package`.
func (v *Visitor) qualifyPackageReferences(typeName string) string {
	return rootQualifyScanRegex.ReplaceAllStringFunc(typeName, func(match string) string {
		segments := strings.Split(match, ".")

		nearer := nearerNamespaceDeclares(segments[0])

		if !nearer && !packageImportLeadingSegments[segments[0]] && !v.transitiveAliases.Contains(segments[0]) {
			return match
		}

		for i, segment := range segments {
			if strings.HasSuffix(segment, PackageSuffix) {
				if i > 0 && packageQualifiedNamespaces[RootNamespace+"."+strings.Join(segments[:i+1], ".")] {
					if nearer {
						return rootQualified(match)
					}

					return v.qualifyPackageReference(match)
				}

				break
			}
		}

		return match
	})
}

// nearerNamespaceDeclares reports whether a namespace around this package's code, below the root, has a namespace or a
// package class called name, which C# finds before the root's.
func nearerNamespaceDeclares(name string) bool {
	for prefix := packageNamespace; prefix != "" && prefix != RootNamespace; {
		nearer := prefix + "." + name

		if strings.HasPrefix(packageNamespace+".", nearer+".") || packageChildNamespaces[nearer] || packageQualifiedNamespaces[nearer] {
			return true
		}

		dot := strings.LastIndex(prefix, ".")

		if dot < 0 {
			break
		}

		prefix = prefix[:dot]
	}

	return false
}

// resolveUsingNamespace answers the namespace a file-level `using <namespace>;` entry imports, or
// false for an entry that is not one (`static …`, `alias = …`) or names no namespace of this
// compilation's go.* closure (System.*). A name binds innermost-first from the file's namespace and
// then as written from the root, exactly as the using directive itself does.
func resolveUsingNamespace(using string) (string, bool) {
	if strings.ContainsAny(using, " =") {
		return "", false
	}

	if rooted, ok := strings.CutPrefix(using, "global::"); ok {
		return rooted, packageChildNamespaces[rooted]
	}

	for prefix := packageNamespace; prefix != ""; {
		if candidate := prefix + "." + using; packageChildNamespaces[candidate] {
			return candidate, true
		}

		dot := strings.LastIndex(prefix, ".")

		if dot == -1 {
			break
		}

		prefix = prefix[:dot]
	}

	// Past every enclosing namespace, the name binds AS WRITTEN from the root. A rooted using spelled without
	// global:: (`using go.@internal;`, crypto/tls's conn.cs) is that case, and the walk above never tried it, so
	// the file's capture of a bare `sync_package.Mutex` by internal/sync went unseen.
	if packageChildNamespaces[using] {
		return using, true
	}

	return "", false
}

// collectMethodNamespaceUsings records, before a file's body is visited, every namespace
// addMethodPackageNamespaceUsing will add to it while the body is visited -- the one `using` source
// that lands AFTER package references are already emitted (imports are the first declarations of every
// Go file, so their usings are all in place before any other declaration). A superset is harmless:
// qualifyPackageReference only spells a reference in full on a hit, which is always correct.
func (v *Visitor) collectMethodNamespaceUsings(file *ast.File) {
	v.methodNamespaceUsings = hashset.HashSet[string]{}

	ast.Inspect(file, func(node ast.Node) bool {
		if selectorExpr, ok := node.(*ast.SelectorExpr); ok {
			if sel, ok := v.info.Selections[selectorExpr]; ok && (sel.Kind() == types.MethodVal || samePackagePromotion(sel)) {
				if namespace, ok := v.methodPackageNamespace(sel.Obj().Pkg()); ok {
					v.methodNamespaceUsings.Add(namespace)
				}
			}
		}

		return true
	})

	// A defined type's Go method set entries call methods no selector in the file names (`type List metav1.List`)
	for _, decl := range file.Decls {
		if genDecl, ok := decl.(*ast.GenDecl); ok && genDecl.Tok == token.TYPE {
			for _, spec := range genDecl.Specs {
				typeSpec := spec.(*ast.TypeSpec)

				for _, method := range v.definedTypeEntryMethods(typeSpec, v.getIdentType(typeSpec.Name)) {
					if namespace, ok := v.methodPackageNamespace(method.Pkg()); ok {
						v.methodNamespaceUsings.Add(namespace)
					}
				}
			}
		}
	}

	for _, typeSpec := range v.localTypeSpecs(file) {
		for _, method := range v.definedTypeEntryMethods(typeSpec, v.getIdentType(typeSpec.Name)) {
			if namespace, ok := v.methodPackageNamespace(method.Pkg()); ok {
				v.methodNamespaceUsings.Add(namespace)
			}
		}
	}
}

// collectTransitiveUsingAliases records, before a file's body is visited, the canonical alias of every
// foreign package whose type the body can name: the aliases visitFile supplies once the body is done
// (referencedForeignPackages), which are not known while the body's package references are spelled. It
// reads the type of every expression and declared object in the file, the population collectTypePackages
// sees a subset of. A superset is harmless, as for collectMethodNamespaceUsings: qualifyPackageReference
// only spells a reference in full on a hit, which is always correct.
func (v *Visitor) collectTransitiveUsingAliases(file *ast.File) {
	v.transitiveAliases = hashset.HashSet[string]{}

	paths := hashset.HashSet[string]{}
	seen := map[types.Type]bool{}

	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.Ident:
			if obj := v.info.Defs[node]; obj != nil {
				v.walkTypePackages(obj.Type(), seen, paths.Add)
			}

			if obj := v.info.Uses[node]; obj != nil {
				v.walkTypePackages(obj.Type(), seen, paths.Add)
			}
		case ast.Expr:
			v.walkTypePackages(v.info.TypeOf(node), seen, paths.Add)
		}

		return true
	})

	// A defined type's Go method set entries have signatures that nothing in the file names: over a struct with bytes.Buffer
	// and fs.FileInfo, `type App store` takes entries with an io.Writer, so the file gets `using io = io_package;`, and the
	// struct's own `io.fs_package.FileInfo` has to be written in full (CS0426). The forwarders of an interface embedded
	// below a struct embed are the same (deepPromotedInterfaces).
	for _, decl := range file.Decls {
		if genDecl, ok := decl.(*ast.GenDecl); ok && genDecl.Tok == token.TYPE {
			for _, spec := range genDecl.Specs {
				typeSpec := spec.(*ast.TypeSpec)

				identType := v.getIdentType(typeSpec.Name)

				for _, method := range v.definedTypeEntryMethods(typeSpec, identType) {
					v.walkTypePackages(method.Type(), seen, paths.Add)
				}

				if _, isStruct := typeSpec.Type.(*ast.StructType); !isStruct || identType == nil {
					continue
				}

				for _, deep := range deepPromotedInterfaces(identType, v.pkg) {
					for _, method := range deep.methods {
						v.walkTypePackages(method.Type(), seen, paths.Add)
					}
				}
			}
		}
	}

	for _, typeSpec := range v.localTypeSpecs(file) {
		for _, method := range v.definedTypeEntryMethods(typeSpec, v.getIdentType(typeSpec.Name)) {
			v.walkTypePackages(method.Type(), seen, paths.Add)
		}
	}

	for path := range paths {
		alias, _ := packageUsingAlias(path)
		v.transitiveAliases.Add(emittedUsingAlias(alias))
	}
}

// packageUsingAlias returns the canonical C# using alias and target namespace for a Go import path,
// matching visitImportSpec's unaliased-import emission (`using <alias> = <namespace>;`). Used both to
// decide whether an import already emitted the canonical alias and to synthesize it in visitFile for a
// foreign type referenced without a canonical import.
func packageUsingAlias(importPath string) (alias string, namespace string) {
	namespace = rootQualifyIfAmbiguous(convertImportPathToNamespace(importPath, PackageSuffix))

	name := namespace

	if lastDot := strings.LastIndex(namespace, "."); lastDot != -1 {
		name = namespace[lastDot+1:]
	}

	alias = getSanitizedImport(strings.TrimSuffix(name, PackageSuffix))

	return alias, namespace
}

// emittedUsingAlias answers packageUsingAlias's alias as the package renames it (importQualifier). The renames are keyed
// by the Go name, and the alias of a package a C# keyword names is already escaped: k8s.io/apimachinery's
// managedfieldstest names types of managedfields/internal, whose namespace makes `internal` a child too, so its files
// spelled `Δinternal.TypeConverter` while the using supplied for it read `using @internal = …;` (CS0246 x6).
func emittedUsingAlias(alias string) string {
	return emittedImportQualifier(strings.TrimPrefix(alias, "@"))
}

// resolveGorootVendoredPath maps a GOROOT-vendored import path to its ON-DISK form: a stdlib
// package imports `golang.org/x/text/transform` (the type info also carries the unprefixed
// path), but the converted package - its namespace, csproj, and output directory - lives at
// `vendor/golang.org/x/text/transform`, the key the stdlib dependency graph uses
// (stdLibConverter). Every namespace-text derivation must agree, or consumers emit
// `go.golang.org...` refs that exist nowhere (bidirule's 25 CS0234). The dotted-domain first
// segment is the cheap pre-filter (no plain stdlib path contains a dot).
//
// Only a package of the standard library resolves an import through GOROOT/src/vendor. A module
// package that imports golang.org/x/text/transform gets the MODULE's package, a different package
// from std's vendored copy, so outside GOROOT the path is returned as written (see
// currentPackageOutsideGoroot). A std-vendored package that a module package reaches through the
// type graph already carries its `vendor/` path there.
func resolveGorootVendoredPath(importPath string) string {
	if currentPackageOutsideGoroot {
		return importPath
	}

	firstSegment := importPath

	if idx := strings.Index(firstSegment, "/"); idx >= 0 {
		firstSegment = firstSegment[:idx]
	}

	if !strings.Contains(firstSegment, ".") || strings.HasPrefix(importPath, "vendor/") {
		return importPath
	}

	if _, err := os.Stat(filepath.Join(build.Default.GOROOT, "src", "vendor", filepath.FromSlash(importPath))); err == nil {
		return "vendor/" + importPath
	}

	return importPath
}

// majorVersionSegmentRegex matches a Go module major-version path segment (v2, v3, …).
var majorVersionSegmentRegex = regexp.MustCompile(`^v[0-9]+$`)

func convertImportPathToNamespace(importPath string, packageSuffix string) string {
	importPath = resolveGorootVendoredPath(importPath)

	// The import GRAPH is keyed by the path as written; only the emitted NAMESPACE elides the
	// repository's own `go2cs/` module marker, and it must elide it here for the same reason
	// getProjectName does on the declaration side — see trimGo2CSModulePrefix.
	graphKey := importPath

	importPath = trimGo2CSModulePrefix(importPath)

	// Split import path by "/"
	importPathParts := strings.Split(importPath, "/")

	// The emitted class is <packageName>_package, and a Go package name can differ from its
	// import-path's last segment — github.com/mattn/go-isatty is `package isatty`, and a hyphen in
	// the segment (`go-isatty`) is not even a valid C# identifier. Use the actual package name
	// (from the module-aware import graph, which is populated with valid Go identifiers) for the
	// last (class) segment whenever the graph knows it.
	//
	// This used to exclude the standard library, on the reasoning that a stdlib package is named
	// for its directory so its references would stay byte-identical. The premise holds for every
	// stdlib package but one, and the exception was invisible until darwin was built at all:
	// crypto/x509/internal/macos is `package macOS`, so the DECLARATION side emitted macOS_package
	// while every importer emitted macos_package, and C# is case-sensitive — CS0234 on
	// go.crypto.x509.@internal.macos_package, from crypto/x509's own root_darwin.cs. Censused
	// across all three targets, the stdlib paths whose name differs from their tail are exactly
	// four: crypto/x509/internal/macos (darwin only), math/rand/v2 and
	// internal/trace/internal/testgen/go122 and runtime/internal/wasitest (every target). The
	// second reaches the identical answer through the /vN branch below (math.rand.v2.rand_package),
	// and nothing in the corpus imports the last two — so trusting the graph everywhere keeps the
	// promise the exclusion was making, instead of asserting it.
	//
	// When the name differs from the tail in a way that could COLLIDE, the tail stays in the namespace and
	// the name is appended as the class segment instead: see packageKeepsDirectorySegment.
	if meta, ok := importPackageDirs[graphKey]; ok && meta.Name != "" && len(importPathParts) > 0 {
		if tail := importPathParts[len(importPathParts)-1]; packageKeepsDirectorySegment(tail, meta.Name) {
			importPathParts[len(importPathParts)-1] = keptDirectorySegment(tail, meta.Name, meta.Dir)
			importPathParts = append(importPathParts, meta.Name)
		} else {
			importPathParts[len(importPathParts)-1] = meta.Name
		}
	} else if len(importPathParts) > 1 {
		// A MAJOR-VERSION directory (`math/rand/v2`): the Go package is named for the PARENT
		// segment (`rand`), and the emitted class follows the package NAME beneath the version
		// segment — namespace go.math.rand.v2 + class rand_package, as packageKeepsDirectorySegment
		// composes it with the graph's name. The path-derived v2_package exists nowhere (CS0234,
		// internal/concurrent importing math/rand/v2). Convention-based: a /vN dir hosts the
		// parent-named package (true stdlib-wide; a package literally named vN would need the
		// type-graph name instead).
		if last := importPathParts[len(importPathParts)-1]; majorVersionSegmentRegex.MatchString(last) {
			importPathParts = append(importPathParts, importPathParts[len(importPathParts)-2])
		}
	}

	// Update all import path parts to sanitized identifiers. getSanitizedImport maps a hyphen/tilde in
	// a segment to an underscore (github.com/mattn/go-isatty) and splits the segment on its dots so an
	// embedded C# keyword is escaped per namespace level (the `in` of gopkg.in → `gopkg.@in`), which is
	// exactly what the DECLARATION side (getProjectName → getCoreSanitizedIdentifier) has always done —
	// the two agreeing is what makes a `gopkg.in/*` dependency referenceable from its importers.
	//
	// A namespace element also takes the declaring side's golib-reserved rename (importNamespaceElement):
	// a `slice/` directory is `Δslice` on both sides. The class element keeps getSanitizedImport alone,
	// since it may already carry the `_package` suffix the rename would otherwise read as reserved.
	for i, part := range importPathParts {
		if i == len(importPathParts)-1 {
			importPathParts[i] = getSanitizedImport(part + packageSuffix)
			continue
		}

		importPathParts[i] = importNamespaceElement(part)
	}

	return strings.Join(importPathParts, ".")
}

// packageClassPath returns pkgPath with its FINAL segment replaced by the Go package NAME — the
// segment the package's emitted C# class (`<name>_package`) is named for. The two agree for nearly
// every package (a Go package is named for its directory), so this normally returns pkgPath
// unchanged; they differ when the path tail is a major-version directory (math/rand/v2 is
// `package rand`: class rand_package under namespace go.math.rand.v2, so a string-path renderer that
// composes a `<path>_package.<Type>` intermediate from the raw path targets the nonexistent
// `v2_package` — CS0426/CS0234, sort's test suite importing math/rand/v2) or a module directory
// named differently from its package (github.com/mattn/go-isatty is `package isatty`). Unlike the
// convention-based /vN branch above, this works from the type graph's authoritative package name.
//
// A package that keeps its directory segment (packageKeepsDirectorySegment) appends the name instead of
// replacing the tail with it, so the returned path names the same class the namespace builder does.
//
// A path with no "/" is its own tail, as it is to the declaring side (namespaceWithDirectorySegment) and to the
// import alias: `module myapp` with a root `package clock` declares myapp.clock_package. Skipping the rewrite there
// spelled every type reference that comes through here, a GoImplement record among them, as myapp_package (CS0246).
func packageClassPath(pkgPath string, pkgName string) string {
	idx := strings.LastIndex(pkgPath, "/")

	if tail := pkgPath[idx+1:]; tail != pkgName {
		if packageKeepsDirectorySegment(tail, pkgName) {
			return pkgPath[:idx+1] + keptDirectorySegment(tail, pkgName, loadedPackageDir(pkgPath)) + "/" + pkgName
		}

		return pkgPath[:idx+1] + pkgName
	}

	return pkgPath
}

// packageKeepsDirectorySegment reports whether a package whose import path ends in tail, and whose Go
// package name is name, keeps tail as a namespace segment of its own, with the class named for the
// package beneath it (`…/teststructs/foo1`, `package foo` → namespace `….teststructs.foo1`, class
// `foo_package`).
//
// Dropping the tail is what the namespace has always done, and it is safe while the class carries the
// tail's spelling. Once the name differs from the tail, two directories under one parent can declare the
// same name — go-cmp's cmp/internal/teststructs/foo1 and foo2 are both `package foo` — and dropping the
// tail makes them one fully qualified type (CS0433 in any compilation that references both). Go's own
// identity for a package is its import path, so the path is what keeps them apart. Producer and consumer
// both decide from the import path and the package name alone, so they agree with no registry.
//
// A major-version tail is such a difference, in both of its spellings: a /vN directory (`math/rand/v2` is
// `package rand`) and a name.vN suffix (`gopkg.in/yaml.v3` is `package yaml`). Both were exempt until
// 2026-12-14 on the premise that they could not collide, and two majors of ONE path do: go.yaml.in/yaml/v2
// and /v3 are both `package yaml`, and kube-openapi's util/proto imports both (CS0433 x2 on
// go.yaml.in.yaml.yaml_package). So the version stays a namespace segment: go.math.rand.v2.rand_package.
//
// One difference keeps today's spelling, because it cannot collide: a difference in case only
// (`crypto/x509/internal/macos` is `package macOS`). Go's module rules forbid two paths in one module that
// differ only by case, so the parent cannot hold a second such sibling.
//
// `package main` never moves either: it emits as its own executable and is never referenced. An
// external test package stays in its production package's namespace: its project asks for the package it
// tests. So a name that ends in _test is here an ordinary package's own, and is read whole.
func packageKeepsDirectorySegment(tail, name string) bool {
	switch {
	case name == "" || name == tail || name == "main":
		return false
	case strings.EqualFold(name, tail):
		return false
	}

	return true
}

// namespaceWithDirectorySegment is the DECLARATION side of packageKeepsDirectorySegment: it appends the
// import path's tail to a namespace composed without it (getProjectName's), when the package keeps it.
func namespaceWithDirectorySegment(namespace, importPath, name, dir string) string {
	tail := importPath

	if idx := strings.LastIndex(tail, "/"); idx != -1 {
		tail = tail[idx+1:]
	}

	if !packageKeepsDirectorySegment(tail, name) {
		return namespace
	}

	return namespace + "." + declaredNamespaceElement(keptDirectorySegment(tail, name, dir))
}

// keptDirectorySegment is the spelling of the segment a package keeps (packageKeepsDirectorySegment): its directory's
// name, marked at its end when a package in the directory below declares the same class.
//
// client-go's discovery/cached is `package memory` and has a directory memory that holds a `package memory`. The first
// keeps its directory, so its class is discovery.cached.memory_package, and that is the class the second has always
// been. A program that reached both stopped with CS0433. The package above takes the mark, discovery.cachedΔ, because
// the one below may be imported by a program that has never heard of the clash. A module's directory names are ASCII,
// so no directory is spelled with the mark.
//
// Both sides ask the package's own directory, which the declaring side converts and the import graph names, so they
// agree with no registry.
func keptDirectorySegment(tail, name, dir string) string {
	if childDeclaresPackage(dir, strings.TrimSuffix(name, "_test")) {
		return tail + ShadowVarMarker
	}

	return tail
}

// childPackageAnswers remembers childDeclaresPackage's answers for the run: every reference to a package asks.
var childPackageAnswers = make(map[string]bool)

// childDeclaresPackage reports whether a directory directly below dir, of the same module, is named name but for its
// case and holds a package name: the one whose class lands where the package in dir would put its own. A child that is
// a module of its own is not in this module's archive, so the importing side cannot see it, and it is not counted.
func childDeclaresPackage(dir, name string) bool {
	if dir == "" || name == "" {
		return false
	}

	key := filepath.Clean(dir) + "\x00" + name

	if answer, ok := childPackageAnswers[key]; ok {
		return answer
	}

	answer := false
	entries, _ := os.ReadDir(dir)

	for _, entry := range entries {
		if !entry.IsDir() || !strings.EqualFold(entry.Name(), name) {
			continue
		}

		child := filepath.Join(dir, entry.Name())

		if _, err := os.Stat(filepath.Join(child, "go.mod")); err == nil {
			continue
		}

		if directoryDeclaresPackage(child, name) {
			answer = true
			break
		}
	}

	childPackageAnswers[key] = answer

	return answer
}

// directoryDeclaresPackage reports whether a Go file of dir that is no test says `package name`. A build constraint is
// not read: which target the run converts for may not move a class.
func directoryDeclaresPackage(dir, name string) bool {
	files, _ := os.ReadDir(dir)

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".go") || strings.HasSuffix(file.Name(), "_test.go") {
			continue
		}

		parsed, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, file.Name()), nil, parser.PackageClauseOnly)

		if err == nil && parsed.Name.Name == name {
			return true
		}
	}

	return false
}

// loadedPackageDir is the source directory of a package this conversion knows by its import path: one it imports, or
// the one it converts.
func loadedPackageDir(importPath string) string {
	if meta, ok := importPackageDirs[importPath]; ok {
		return meta.Dir
	}

	if currentPackageSource != nil && currentPackageSource.PkgPath == importPath {
		return currentPackageSource.Dir
	}

	return ""
}
