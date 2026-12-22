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
using static go.ClosedAdapterInstantiations.boxlib_package;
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
[assembly: GoImplement(typeof(Wrap<>), typeof(Named))]
[assembly: GoImplement<Inner, Named>(Pointer = true)]
[assembly: GoImplement<Inner, Named>]
[assembly: GoImplement<Ints, Getter<slice<nint>>>]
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
[assembly: GoPositionMap("boxlib.go", "boxlib.cs", "AA0WAAkOgoIAChAADhgAChSC2ILa2ICA")]
// </GoSourcePositionMaps>

namespace go.ClosedAdapterInstantiations;

using static go.ClosedAdapterInstantiations.boxlib_package;

[GoPackage("boxlib", ImportPath = "go2cs/ClosedAdapterInstantiations/boxlib")]
public static partial class boxlib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Conv<T, R> {}
    public partial interface Getter<T> {}
    public partial interface Keyed {}
    public partial interface Named {}
    public partial interface Tagged<T> {}
    public partial struct Counted {}
    [GoValueClone("ΔK", "ΔV")] public partial struct Entry<K, V> {}
    public partial struct Fixed<T> {}
    public partial struct Inner {}
    public partial struct Ints {}
    public partial struct Plain {}
    public partial struct Same<A, B> {}
    public partial struct Strings {}
    [GoValueClone("V")] public partial struct Wrap<T> {}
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
[GoMethodHost(typeof(boxlib_package.Counted)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class boxlibᴛCounted;
[GoMethodHost(typeof(boxlib_package.Entry<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class boxlibᴛEntry;
[GoMethodHost(typeof(boxlib_package.Fixed<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class boxlibᴛFixed;
[GoMethodHost(typeof(boxlib_package.Inner)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class boxlibᴛInner;
[GoMethodHost(typeof(boxlib_package.Ints)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class boxlibᴛInts;
[GoMethodHost(typeof(boxlib_package.Plain)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class boxlibᴛPlain;
[GoMethodHost(typeof(boxlib_package.Same<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class boxlibᴛSame;
[GoMethodHost(typeof(boxlib_package.Strings)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class boxlibᴛStrings;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class boxlibᴛCounted {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Tag(this ref Counted c) => boxlib_package.Tag⁔(ref c);
}
partial class boxlibᴛEntry {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static K Key<K, V>(this Entry<K, V> e) => boxlib_package.Key⁔<K, V>(e);
}
partial class boxlibᴛFixed {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Do<T>(this ref Fixed<T> f, T _) => boxlib_package.Do⁔<T>(ref f, _);
}
partial class boxlibᴛInner {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this Inner i) => boxlib_package.Name⁔(i);
}
partial class boxlibᴛInts {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<nint> Get(this Ints i) => boxlib_package.Get⁔(i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Size(this Ints i) => boxlib_package.Size⁔(i);
}
partial class boxlibᴛPlain {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Tag(this Plain p) => boxlib_package.Tag⁔(p);
}
partial class boxlibᴛSame {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Tag<A, B>(this Same<A, B> s) => boxlib_package.Tag⁔<A, B>(s);
}
partial class boxlibᴛStrings {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<@string> Get(this ref Strings s) => boxlib_package.Get⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Size(this ref Strings s) => boxlib_package.Size⁔(ref s);
}
// </MethodForwarders>
