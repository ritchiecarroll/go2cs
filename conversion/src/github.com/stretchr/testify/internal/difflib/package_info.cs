// go2cs code converter defines `global using` statements here for imported type
// aliases as package references are encountered via `import' statements. Exported
// type aliases that need a `global using` declaration will be loaded from the
// referenced package by parsing its 'package_info.cs' source file and reading its
// defined `GoTypeAlias` attributes.

// Package name separator "dot" used in imported type aliases is extended Unicode
// character '\uA4F8' which is a valid character in a C# identifier name. This is
// used to simulate Go's package level type aliases since C# does not yet support
// importing type aliases at a namespace level.

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static go.github.com.stretchr.testify.@internal.difflib_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// For encountered type alias declarations, e.g., `type Table = map[string]int`,
// go2cs code converter will generate a `global using` statement for the alias in
// the converted source, e.g.: `global using Table = go.map<go.@string, nint>;`.
// Although scope of `global using` is available to all files in the project, all
// converted Go code for the project targets the same package, so `global using`
// statements will effectively have package level scope.

// Additionally, `GoTypeAlias` attributes will be generated here for exported type
// aliases. This allows the type alias to be imported and used from other packages
// when referenced.

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// This is a Go internal or vendored package: Go lets only code at or below the root named
// below import it. It stays public to .NET, so go2cs-gen and go.lib's analyzer warn
// (GO2CS0022) on hand-written C# that names its types from outside that root.
[assembly: GoInternalRoot("github.com/stretchr/testify")]

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(SequenceMatcher))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/internal/difflib/difflib.go", "difflib.cs", "AAs6goKUpoKClAAdcIKCgqiCggACGLKClIKCqrKClIKCgoKmhIKCgoKogoKCgoKmgrqCgoKCgoKmgqaCpoKCAAI8AAAYuoKGgoSClIKUgoKCpq6ElIYAAhSElIamAAIcooKmgoKCooKClIKCppSYgqKEooiagpSmgqaCggACJKKClJKCgoyigoKCgoKClIKUhoKmgq6CgpSCgpaCgrKUgoKylIKCgoK2gpSCgpSUgpSohIKCgpSClAANRIKCkqKClJKCpoKmgoKCgoKCgpSCgpSCgoKUgoK4goKCgIKkgrKCgoKmlIKCgriCgoLcqIKCgqiEgoKClIKUqoKCgg==", "302-315:1;493-496:1;497-500:2", "", "293=min/2/2/1", "333:17")]
// </GoSourcePositionMaps>

namespace go.github.com.stretchr.testify.@internal;

using static go.github.com.stretchr.testify.@internal.difflib_package;

[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
[GoPackage("difflib", ImportPath = "github.com/stretchr/testify/internal/difflib")]
public static partial class difflib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial struct Match {}
    public partial struct OpCode {}
    [GoBoxViews] public partial struct SequenceMatcher {}
    public partial struct UnifiedDiff {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbufio() => builtin.initPackage(typeof(bufio_package));
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(difflib_package.SequenceMatcher)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class difflibᴛSequenceMatcher;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class difflibᴛSequenceMatcher {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetSeqs(this ж<SequenceMatcher> Ꮡm, slice<@string> a, slice<@string> b) => difflib_package.SetSeqs⁔(Ꮡm, a, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetSeq1(this ж<SequenceMatcher> Ꮡm, slice<@string> aʗp) => difflib_package.SetSeq1⁔(Ꮡm, aʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetSeq2(this ж<SequenceMatcher> Ꮡm, slice<@string> bʗp) => difflib_package.SetSeq2⁔(Ꮡm, bʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void chainB(this ref SequenceMatcher m) => difflib_package.chainB⁔(ref m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool isBJunk(this ref SequenceMatcher m, @string s) => difflib_package.isBJunk⁔(ref m, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Match findLongestMatch(this ref SequenceMatcher m, nint alo, nint ahi, nint blo, nint bhi) => difflib_package.findLongestMatch⁔(ref m, alo, ahi, blo, bhi);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<Match> GetMatchingBlocks(this ж<SequenceMatcher> Ꮡm) => difflib_package.GetMatchingBlocks⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<OpCode> GetOpCodes(this ж<SequenceMatcher> Ꮡm) => difflib_package.GetOpCodes⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<slice<OpCode>> GetGroupedOpCodes(this ж<SequenceMatcher> Ꮡm, nint n) => difflib_package.GetGroupedOpCodes⁔(Ꮡm, n);
}
// </MethodForwarders>
