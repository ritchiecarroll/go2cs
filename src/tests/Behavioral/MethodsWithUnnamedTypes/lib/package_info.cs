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
using static go.MethodsWithUnnamedTypes.lib_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b436170282920696e743b204c656e282920696e747d", "Backend_y")]
[assembly: GoDynamicTypeLift("696e746572666163657b436c6f73652829206572726f727d", "Walk_func_c")]
[assembly: GoDynamicTypeLift("696e746572666163657b496e28696e746572666163657b4c656e282920696e747d2920696e746572666163657b4c656e282920696e747d7d", "Backend_xᴛ1")]
[assembly: GoDynamicTypeLift("696e746572666163657b496e287920696e746572666163657b4c656e282920696e747d2920696e746572666163657b4c656e282920696e747d7d", "Backend_xᴛ1")]
[assembly: GoDynamicTypeLift("696e746572666163657b4c656e282920696e747d", "Backend_x")]
[assembly: GoDynamicTypeLift("7374727563747b4b20696e747d", "Backend_m")]
[assembly: GoDynamicTypeLift("7374727563747b4e20696e747d", "Backend_r")]
[assembly: GoDynamicTypeLift("7374727563747b5720696f2e5772697465723b20462066756e6328696f2e57726974657229206572726f727d", "Each_f")]
[assembly: GoDynamicTypeLift("7374727563747b5820696e747d", "NewTable_type")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<Impl, Backend>(Pointer = true)]
[assembly: GoImplement<List, Backend_x>]
[assembly: GoImplement<List, Backend_y>]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "ACky0oiGgKSClKKClJSIlIYABxIACQyClIKUuIKCAAkOgg==", "33-33:1;88-88:1")]
// </GoSourcePositionMaps>

namespace go.MethodsWithUnnamedTypes;

using static go.MethodsWithUnnamedTypes.lib_package;
using ꓸꓸꓸBackend_m = variadic<lib_package.Backend_m>;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Backend {}
    public partial interface Backend_x {}
    public partial interface Backend_xᴛ1 {}
    public partial interface Backend_y {}
    public partial interface Walk_func_c {}
    public partial interface Walker {}
    public partial struct Backend_m {}
    public partial struct Backend_r {}
    public partial struct Each_f {}
    public partial struct Impl {}
    public partial struct List {}
    public partial struct NewTable_type {}
    [GoValueClone("ΔA", "ΔB")] public partial struct Pair<A, B> {}
    public partial struct Table {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Impl)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛImpl;
[GoMethodHost(typeof(lib_package.List)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛList;
[GoMethodHost(typeof(lib_package.Pair<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛPair;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛImpl {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this ref Impl i) => lib_package.Name⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Each(this ж<Impl> Ꮡi, Func<Each_f, nint> f) => lib_package.Each⁔(Ꮡi, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<Backend_r> r, map<@string, ж<Backend_m>> m) Rows(this ref Impl i, nint n) => lib_package.Rows⁔(ref i, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Add(this ref Impl i, Backend_m k, params ꓸꓸꓸBackend_m moreʗp) => lib_package.Add⁔(ref i, k, moreʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static Backend_y /*y*/ Grow(this ref Impl i, Backend_x x) => lib_package.Grow⁔(ref i, x);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Nest(this ref Impl i, Backend_xᴛ1 x) => lib_package.Nest⁔(ref i, x);
}
partial class libᴛList {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Len(this List l) => lib_package.Len⁔(l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Cap(this List l) => lib_package.Cap⁔(l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Backend_x In(this List l, Backend_x y) => lib_package.In⁔(l, y);
}
partial class libᴛPair {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static A First<A, B>(this Pair<A, B> p) => lib_package.First⁔<A, B>(p);
}
// </MethodForwarders>
