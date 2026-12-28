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
using cmp = go.cmp_package;
using fmt = go.fmt_package;
using strings = go.strings_package;
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static go.main_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b4a6f696e287362202a737472696e67732e4275696c646572297d", "joiner_T")]
[assembly: GoDynamicTypeLift("696e746572666163657b666d742e537472696e6765723b20636f6d70617261626c657d", "keyed_T")]
[assembly: GoInlineConstraintLift("joiner", 0, "joiner_T")]
[assembly: GoInlineConstraintLift("keyed", 0, "keyed_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<label, keyed_T>]
[assembly: GoImplement<part, joiner_T>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("ForwarderConstraintAlias.go", "ForwarderConstraintAlias.cs", "AAsY+pCUlpCU+pCU+pCUAAwQkJQACwqigoKmuJSCgoKClJSUgpQ=")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;
using cmp = go.cmp_package;
using fmt = go.fmt_package;
using strings = go.strings_package;
using time = go.time_package;

[GoPackage("main")]
[GoTestMatchingConsoleOutput]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface joiner_T {}
    internal partial interface keyed_T {}
    [GoValueClone("v")] internal partial struct box<T> {}
    [GoValueClone("v")] internal partial struct joiner<T> {}
    [GoValueClone("v")] internal partial struct keyed<T> {}
    internal partial struct label {}
    internal partial struct pair<T> {}
    internal partial struct part {}
    internal partial struct span<T> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.box<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛbox;
[GoMethodHost(typeof(main_package.joiner<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛjoiner;
[GoMethodHost(typeof(main_package.keyed<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛkeyed;
[GoMethodHost(typeof(main_package.pair<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛpair;
[GoMethodHost(typeof(main_package.span<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛspan;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛbox {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Show<T>(this box<T> b) where T : fmt.Stringer => main_package.Show⁔<T>(b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Reset<T>(this ref box<T> b, T v) where T : fmt.Stringer => main_package.Reset⁔<T>(ref b, v);
}
partial class mainᴛjoiner {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Build<T>(this joiner<T> j) where T : joiner_T => main_package.Build⁔<T>(j);
}
partial class mainᴛkeyed {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Same<T>(this keyed<T> k, T o) where T : keyed_T => main_package.Same⁔<T>(k, o);
}
partial class mainᴛpair {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T Max<T>(this pair<T> p) where T : /* cmp.Ordered */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new() => main_package.Max⁔<T>(p);
}
partial class mainᴛspan {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T Twice<T>(this span<T> s) where T : /* interface{~int32 | time.Duration} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new() => main_package.Twice⁔<T>(s);
}
// </MethodForwarders>
