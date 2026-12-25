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
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<H, labeler>(Pointer = true)]
[assembly: GoImplement<stack, pusher>(Pointer = true)]
[assembly: GoImplement<sw, setter>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("basic.cs", 132, 5, 1)]
[assembly: GoBoundedGoroutine("main.cs", 117, 5, 0)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("basic.go", "basic.cs", "ABYugoKSgICigoKCkqCi2NigopSCgpKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKSkpKCgoKCkpKC2IKSgLKUgoKCkoKSgoKCgg==", "", "", "", "91:17,92:17,93:17,100:23,129:21,132:21,136:25")]
[assembly: GoPositionMap("constants.go", "constants.cs", "ABw4goKCkqCigICioKLYgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKSgJKAkpSCgoKQgJKCgqCAkg==", "63-63:1;64-64:2;70-70:1;73-73:2", "", "", "70:23,75:17,77:17,78:17,79:17", "82:52,83:9,85:52,86:9")]
[assembly: GoPositionMap("main.go", "main.cs", "ABQkkqCigpKgooCAooKQ2ICA6IKCgoKygpKSkpKSkpKSkpKSgoKCgoKCkpKCgoKAkoKUgoKCgoKQkoKQkpI=", "61-61:1;70-70:1;72-72:2", "37=main.sw.set", "", "77:23,79:23,81:23,83:23,85:23,87:23,89:23,91:23,92:17,93:17,94:27,95:27,96:27,97:23,103:17", "105:58,106:9")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;
using ꓸꓸꓸlabel = variadic<main_package.label>;
using ꓸꓸꓸnint = variadic<nint>;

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
    internal partial interface labeler {}
    internal partial interface pusher {}
    internal partial interface setter {}
    [GoValueClone("v")] internal partial struct cell<T> {}
    internal partial struct flag {}
    internal partial struct gate {}
    internal partial struct label {}
    internal partial struct level {}
    internal partial struct name {}
    internal partial struct ratio {}
    internal partial struct sender {}
    internal partial struct stack {}
    internal partial struct sw {}
    internal partial struct token {}
    public partial struct H {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.H)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛH;
[GoMethodHost(typeof(main_package.stack)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛstack;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛH {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void label(this ref H h, label n) => main_package.label⁔(ref h, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void val(this H h, label n) => main_package.val⁔(h, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void two(this ref H h, label n, level l) => main_package.two⁔(ref h, n, l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void rat(this ref H h, ratio r, @string s) => main_package.rat⁔(ref h, r, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void many(this ref H h, nint a, params ꓸꓸꓸlabel nʗp) => main_package.many⁔(ref h, a, nʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error res(this ref H h, label n) => main_package.res⁔(ref h, n);
}
partial class mainᴛstack {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void push(this ref stack s, nint n) => main_package.push⁔(ref s, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void note(this ref stack s, @string t) => main_package.note⁔(ref s, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void both(this ref stack s, nint n, @string t) => main_package.both⁔(ref s, n, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) result(this ref stack s, nint n) => main_package.result⁔(ref s, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void @float(this ref stack s, float64 f) => main_package.float⁔(ref s, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void letter(this ref stack s, rune r) => main_package.letter⁔(ref s, r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void complex(this ref stack s, complex128 c) => main_package.complex⁔(ref s, c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void wide(this ref stack s, int64 n, uint8 u) => main_package.wide⁔(ref s, n, u);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void many(this ref stack s, nint first, params ꓸꓸꓸnint restʗp) => main_package.many⁔(ref s, first, restʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void boxed(this ref stack s, any v) => main_package.boxed⁔(ref s, v);
}
// </MethodForwarders>
