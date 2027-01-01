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
using static go.ZeroSizeEmbedOfOtherPackage.head_package;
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
[assembly: GoPositionMap("head.go", "head.cs", "ABAYgsgATqABgoKCkoCAgKKCgoLK")]
// </GoSourcePositionMaps>

namespace go.ZeroSizeEmbedOfOtherPackage;

using static go.ZeroSizeEmbedOfOtherPackage.head_package;

[GoPackage("head")]
public static partial class head_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct both {}
    internal partial struct noCopy {}
    internal partial struct other {}
    [GoValueClone("A")] public partial struct Array {}
    public partial struct Deep {}
    public partial struct Empty {}
    public partial struct Exported {}
    public partial struct Flag {}
    public partial struct Float {}
    [GoValueClone("V")] public partial struct Generic<T> {}
    public partial struct Head {}
    public partial struct Last {}
    public partial struct Mark {}
    public partial struct Marked {}
    public partial struct Middle {}
    public partial struct Mixed {}
    public partial struct Named {}
    public partial struct Nested {}
    public partial struct OverMarked {}
    public partial struct Small {}
    public partial struct Text {}
    public partial struct Two {}
    public partial struct Zeros {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(head_package.Empty)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class headᴛEmpty;
[GoMethodHost(typeof(head_package.Head)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class headᴛHead;
[GoMethodHost(typeof(head_package.Mark)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class headᴛMark;
[GoMethodHost(typeof(head_package.Mixed)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class headᴛMixed;
[GoMethodHost(typeof(head_package.OverMarked)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class headᴛOverMarked;
[GoMethodHost(typeof(head_package.noCopy)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class headᴛnoCopy;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class headᴛEmpty {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this Empty _) => head_package.Name⁔(_);
}
partial class headᴛHead {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Inc(this ref Head h) => head_package.Inc⁔(ref h);
}
partial class headᴛMark {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Set(this ref Mark _) => head_package.Set⁔(ref _);
}
partial class headᴛMixed {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Sum(this Mixed m) => head_package.Sum⁔(m);
}
partial class headᴛOverMarked {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Set(this ref OverMarked recvᴛ) => head_package.Set⁔(ref recvᴛ);
}
partial class headᴛnoCopy {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Lock(this ref noCopy _) => head_package.Lock⁔(ref _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Unlock(this ref noCopy _) => head_package.Unlock⁔(ref _);
}
// </MethodForwarders>
