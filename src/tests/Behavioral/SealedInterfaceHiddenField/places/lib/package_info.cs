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
using static go.SealedInterfaceHiddenField.places.lib_package;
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
[assembly: GoImplement(typeof(Of<>), typeof(Valuer<>))]
[assembly: GoImplement<Acting, Sealed>(Pointer = true)]
[assembly: GoImplement<Acting, Sealed>]
[assembly: GoImplement<Deep, I>(Promoted = true)]
[assembly: GoImplement<Marks, Marker>(Pointer = true)]
[assembly: GoImplement<Outer, I>(Pointer = true)]
[assembly: GoImplement<Outer, I>]
[assembly: GoImplement<T, I>(Pointer = true)]
[assembly: GoImplement<T, I>]
[assembly: GoImplement<T, hidden>]
[assembly: GoImplement<UnimplementedSealed, Sealed>(Pointer = true)]
[assembly: GoImplement<UnimplementedSealed, Sealed>]
[assembly: GoImplement<Wrap, I>(Pointer = true)]
[assembly: GoImplement<Wrap, I>]
[assembly: GoImplement<Wrap, hidden>(Promoted = true)]
[assembly: GoImplement<deep, I>(Promoted = true)]
[assembly: GoImplement<deep, I>]
[assembly: GoImplement<mark, Sentinel>]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "AA4YgpQACA6UlICAAAoUgpTKggAKFsjYAAwSggAKEoLYlpDalJCWoICAAAoOlMCAoqCAgAAICpD4kA==")]
// </GoSourcePositionMaps>

namespace go.SealedInterfaceHiddenField.places;

using static go.SealedInterfaceHiddenField.places.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface hidden {}
    internal partial struct deep {}
    internal partial struct inner {}
    internal partial struct mark {}
    public partial interface Counter {}
    public partial interface I {}
    public partial interface Marker {}
    public partial interface Putter<E> {}
    public partial interface Sealed {}
    public partial interface Sentinel {}
    public partial interface Valuer<E> {}
    public partial interface anyM {}
    public partial struct Acting {}
    public partial struct Deep {}
    [GoTypeArgs("X")] [GoValueClone("V")] public partial struct Kept<X, XΔMarker> {}
    [GoTypeArgs("E", "X")] [GoValueClone("V")] public partial struct KeptPut<E, X, XΔPutter> {}
    public partial struct Marks {}
    [GoValueClone("V")] public partial struct Of<E> {}
    public partial struct Outer {}
    public partial struct T {}
    public partial struct UnimplementedSealed {}
    public partial struct Wrap {}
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
    public interface MarkerΔshape<T> { static abstract void mark(T self); }
    public interface PutterΔshape<T, E> { static abstract void put(T self, E p0); }
    public readonly partial struct MarkerΔshapeDyn<T> : MarkerΔshape<T> { public static void mark(T self) => global::go.golib.GoShapeWitness.As<T, Marker>(self).mark(); }
    public readonly partial struct MarkerΔshapeOf<T> : MarkerΔshape<T> where T : Marker { public static void mark(T self) => self.mark(); }
    public readonly partial struct PutterΔshapeDyn<T, E> : PutterΔshape<T, E> { public static void put(T self, E p0) => global::go.golib.GoShapeWitness.As<T, Putter<E>>(self).put(p0); }
    public readonly partial struct PutterΔshapeOf<T, E> : PutterΔshape<T, E> where T : Putter<E> { public static void put(T self, E p0) => self.put(p0); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Acting)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛActing;
[GoMethodHost(typeof(lib_package.Fn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛFn;
[GoMethodHost(typeof(lib_package.Kept<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛKept;
[GoMethodHost(typeof(lib_package.KeptPut<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛKeptPut;
[GoMethodHost(typeof(lib_package.Marks)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛMarks;
[GoMethodHost(typeof(lib_package.Of<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛOf;
[GoMethodHost(typeof(lib_package.Outer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛOuter;
[GoMethodHost(typeof(lib_package.T)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛT;
[GoMethodHost(typeof(lib_package.UnimplementedSealed)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛUnimplementedSealed;
[GoMethodHost(typeof(lib_package.inner)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛinner;
[GoMethodHost(typeof(lib_package.mark)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛmark;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛActing {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Hello(this Acting _) => lib_package.Hello⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void mustEmbedSealed(this Acting _) => lib_package.mustEmbedSealed⁔(_);
}
partial class libᴛFn {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string m(this Fn f) => lib_package.m⁔(f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this Fn _) => lib_package.Name⁔(_);
}
partial class libᴛKept {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Do<X, XΔMarker>(this Kept<X, XΔMarker> k) where XΔMarker : struct, MarkerΔshape<X> => lib_package.Do⁔<X, XΔMarker>(k);
}
partial class libᴛKeptPut {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Do<E, X, XΔPutter>(this KeptPut<E, X, XΔPutter> k, E e) where XΔPutter : struct, PutterΔshape<X, E> => lib_package.Do⁔<E, X, XΔPutter>(k, e);
}
partial class libᴛMarks {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void mark(this ref Marks m) => lib_package.mark⁔(ref m);
}
partial class libᴛOf {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static E v<E>(this Of<E> o) => lib_package.v⁔<E>(o);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint n<E>(this ref Of<E> o) => lib_package.n⁔<E>(ref o);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void put<E>(this ref Of<E> o, E e) => lib_package.put⁔<E>(ref o, e);
}
partial class libᴛOuter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this Outer _) => lib_package.Name⁔(_);
}
partial class libᴛT {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string m(this T _) => lib_package.m⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this T _) => lib_package.Name⁔(_);
}
partial class libᴛUnimplementedSealed {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Hello(this UnimplementedSealed _) => lib_package.Hello⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void mustEmbedSealed(this UnimplementedSealed _) => lib_package.mustEmbedSealed⁔(_);
}
partial class libᴛinner {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string m(this inner _) => lib_package.m⁔(_);
}
partial class libᴛmark {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void sentinel(this mark _) => lib_package.sentinel⁔(_);
}
// </MethodForwarders>
