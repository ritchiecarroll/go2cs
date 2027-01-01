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
using static go.SealedInterfaceHiddenField.proxied.lib_package;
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
[assembly: GoImplement(typeof(Box<>), typeof(G<>))]
[assembly: GoImplement(typeof(Deep<>), typeof(G<>))]
[assembly: GoImplement(typeof(Hid<,>), typeof(G<>), InterfaceArguments = new[] { 1 })]
[assembly: GoImplement(typeof(Hol<>), typeof(G<>))]
[assembly: GoImplement(typeof(low<>), typeof(G<>))]
[assembly: GoImplement(typeof(low<>), typeof(getter<>))]
[assembly: GoImplement(typeof(mid<>), typeof(G<>))]
[assembly: GoImplement<T, G<@string>>]
[assembly: GoImplement<T, I>(Pointer = true)]
[assembly: GoImplement<T, I>]
[assembly: GoImplement<T, impl>(Promoted = true)]
[assembly: GoImplement<low<@string>, impl>(Closed = true)]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "ABAagoKCgoKkoKKUooKCguqCkNjuABMM7qIACwr4kAALDJLAAAgIwICiwoKU", "58-58:1")]
// </GoSourcePositionMaps>

namespace go.SealedInterfaceHiddenField.proxied;

using static go.SealedInterfaceHiddenField.proxied.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface getter<T> {}
    internal partial interface impl {}
    [GoValueClone("v")] internal partial struct low<T> {}
    internal partial struct mid<T> {}
    public partial interface G<E> {}
    public partial interface I {}
    public partial interface J<E> {}
    [GoValueClone("V")] public partial struct Box<E> {}
    public partial struct Deep<T> {}
    [GoValueClone("low", "a")] public partial struct Hid<A, B> {}
    public partial struct Hol<T> {}
    [GoTypeArgs("T", "X")] [GoValueClone("ΔX")] public partial struct Holder<T, X, XΔG> {}
    [GoValueClone("ΔK", "ΔV")] public partial struct Pair<K, V> {}
    [GoTypeArgs("X")] public partial struct Set<X, XΔI> {}
    public partial struct T {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface GΔshape<T, E> { static abstract E g(T self); }
    public interface IΔshape<T> { static abstract @string g(T self); }
    public readonly partial struct GΔshapeDyn<T, E> : GΔshape<T, E> { public static E g(T self) => global::go.golib.GoShapeWitness.As<T, G<E>>(self).g(); }
    public readonly partial struct GΔshapeOf<T, E> : GΔshape<T, E> where T : G<E> { public static E g(T self) => self.g(); }
    public readonly partial struct IΔshapeDyn<T> : IΔshape<T> { public static @string g(T self) => global::go.golib.GoShapeWitness.As<T, I>(self).g(); }
    public readonly partial struct IΔshapeOf<T> : IΔshape<T> where T : I { public static @string g(T self) => self.g(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Box<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛBox;
[GoMethodHost(typeof(lib_package.Deep<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛDeep;
[GoMethodHost(typeof(lib_package.Hol<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛHol;
[GoMethodHost(typeof(lib_package.Holder<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛHolder;
[GoMethodHost(typeof(lib_package.Pair<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛPair;
[GoMethodHost(typeof(lib_package.Set<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛSet;
[GoMethodHost(typeof(lib_package.low<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛlow;
[GoMethodHost(typeof(lib_package.mid<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛmid;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛBox {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static X g<X>(this Box<X> b) => lib_package.g⁔<X>(b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (X, error) set<X>(this ref Box<X> b, slice<X> p, map<@string, X> m) => lib_package.set⁔<X>(ref b, p, m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint all<E>(this Box<E> b, params variadic<E> xsʗp) => lib_package.all⁔<E>(b, xsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void mark<E>(this Box<E> _) => lib_package.mark⁔<E>(_);
}
partial class libᴛDeep {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T g<T>(this Deep<T> recvᴛ) => lib_package.g⁔<T>(recvᴛ);
}
partial class libᴛHol {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T g<T>(this Hol<T> recvᴛ) => lib_package.g⁔<T>(recvᴛ);
}
partial class libᴛHolder {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static T Ask<T, X, XΔG>(this Holder<T, X, XΔG> h) where XΔG : struct, GΔshape<X, T> => lib_package.Ask⁔<T, X, XΔG>(h);
}
partial class libᴛPair {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Func<A, (B, bool)> g<A, B>(this Pair<A, B> p) => lib_package.g⁔<A, B>(p);
}
partial class libᴛSet {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Set<X, XΔI>> Add<X, XΔI>(this ж<Set<X, XΔI>> Ꮡs, X x) where XΔI : struct, IΔshape<X> => lib_package.Add⁔<X, XΔI>(Ꮡs, x);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string /*r*/ All<X, XΔI>(this ref Set<X, XΔI> s) where XΔI : struct, IΔshape<X> => lib_package.All⁔<X, XΔI>(ref s);
}
partial class libᴛlow {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T g<T>(this low<T> l) => lib_package.g⁔<T>(l);
}
partial class libᴛmid {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T g<T>(this mid<T> recvᴛ) => lib_package.g⁔<T>(recvᴛ);
}
// </MethodForwarders>
