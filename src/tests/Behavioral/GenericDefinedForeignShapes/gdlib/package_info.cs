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
using static go.GenericDefinedForeignShapes.gdlib_package;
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
[assembly: GoImplement(typeof(ViaPtr<>), typeof(Namer))]
[assembly: GoImplement(typeof(W<>), typeof(Namer))]
[assembly: GoImplement(typeof(W<>), typeof(Namer), Promoted = true)]
[assembly: GoImplement<Inner, Namer>(Pointer = true)]
[assembly: GoImplement<embeddedNamer, Namer>]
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
[assembly: GoPositionMap("gdlib.go", "gdlib.cs", "AAkgusqQupSUAAkMAAkYAAYUoKS+")]
// </GoSourcePositionMaps>

namespace go.GenericDefinedForeignShapes;

using static go.GenericDefinedForeignShapes.gdlib_package;

[GoPackage("gdlib")]
public static partial class gdlib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct embeddedNamer {}
    public partial interface Namer {}
    public partial struct Code<T> {}
    public partial struct ID<T> {}
    public partial struct Inner {}
    public partial struct IntID {}
    public partial struct Key<K, V> {}
    public partial struct Small<T> {}
    public partial struct UID<T> {}
    public partial struct UKey<K, V> {}
    [GoValueClone("V")] public partial struct ViaPtr<T> {}
    [GoValueClone("V")] public partial struct W<T> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(gdlib_package.Code<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gdlibᴛCode;
[GoMethodHost(typeof(gdlib_package.ID<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gdlibᴛID;
[GoMethodHost(typeof(gdlib_package.Inner)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gdlibᴛInner;
[GoMethodHost(typeof(gdlib_package.Key<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gdlibᴛKey;
[GoMethodHost(typeof(gdlib_package.UID<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gdlibᴛUID;
[GoMethodHost(typeof(gdlib_package.W<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gdlibᴛW;
[GoMethodHost(typeof(gdlib_package.embeddedNamer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gdlibᴛembeddedNamer;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class gdlibᴛCode {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Bump<T>(this ref Code<T> c) => gdlib_package.Bump⁔<T>(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String<T>(this Code<T> c) => gdlib_package.String⁔<T>(c);
}
partial class gdlibᴛID {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ID<T> Next<T>(this ID<T> id) => gdlib_package.Next⁔<T>(id);
}
partial class gdlibᴛInner {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this ref Inner i) => gdlib_package.Name⁔(ref i);
}
partial class gdlibᴛKey {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String<K, V>(this Key<K, V> k) => gdlib_package.String⁔<K, V>(k);
}
partial class gdlibᴛUID {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Int<T>(this UID<T> u) => gdlib_package.Int⁔<T>(u);
}
partial class gdlibᴛW {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name<T>(this W<T> w) => gdlib_package.Name⁔<T>(w);
}
partial class gdlibᴛembeddedNamer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Name(this embeddedNamer _) => gdlib_package.Name⁔(_);
}
// </MethodForwarders>
