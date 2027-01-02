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
using static go.TypeParamKeywordNames.lib_package;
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
[assembly: GoTypeAlias("From", "go.TypeParamKeywordNames.lib_package.Δfrom")]
[assembly: GoTypeAlias("NotInt", "go.TypeParamKeywordNames.lib_package.Δnot<nint>")]
[assembly: GoTypeAlias("Rune", "go.TypeParamKeywordNames.lib_package.Δrune")]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "AAwYoqaggKSCgoKClKagAAwS0ICkkPiQ")]
[assembly: GoPositionMap("words.go", "words.cs", "AAwQ2NjYAAgagoI=")]
// </GoSourcePositionMaps>

namespace go.TypeParamKeywordNames;

using static go.TypeParamKeywordNames.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Eventer<Δevent> {}
    public partial interface Setter<Δobject> {}
    public partial struct Num<Δoperator> {}
    [GoValueClone("Last")] public partial struct Stream<Δin, Δout> {}
    [GoValueClone("V")] public partial struct Δclosed<T> {}
    public partial struct Δfrom {}
    [GoValueClone("V")] public partial struct Δnint<T> {}
    [GoValueClone("V")] public partial struct Δnot<T> {}
    public partial struct Δrune {}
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
    public interface SetterΔshape<T, Δobject> { static abstract void Set(T self, @string p0); }
    public readonly partial struct SetterΔshapeDyn<T, Δobject> : SetterΔshape<T, Δobject> { static global::System.Action<T, @string> ᴛSet; public static void Set(T self, @string p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛSet, typeof(T), "Set")(self, p0); }
    public readonly partial struct SetterΔshapeOf<T, Δobject> : SetterΔshape<T, Δobject> where T : Setter<Δobject> { public static void Set(T self, @string p0) => self.Set(p0); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Num<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛNum;
[GoMethodHost(typeof(lib_package.Stream<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛStream;
[GoMethodHost(typeof(lib_package.Δclosed<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛΔclosed;
[GoMethodHost(typeof(lib_package.Δfrom)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛΔfrom;
[GoMethodHost(typeof(lib_package.Δnot<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛΔnot;
[GoMethodHost(typeof(lib_package.Δrune)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛΔrune;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛNum {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Add<Δoperator>(this ref Num<Δoperator> n, Δoperator v) where Δoperator : /* ~int | ~float64 */ IAdditionOperators<Δoperator, Δoperator, Δoperator>, ISubtractionOperators<Δoperator, Δoperator, Δoperator>, IMultiplyOperators<Δoperator, Δoperator, Δoperator>, IDivisionOperators<Δoperator, Δoperator, Δoperator>, IIncrementOperators<Δoperator>, IDecrementOperators<Δoperator>, IUnaryNegationOperators<Δoperator, Δoperator>, IEqualityOperators<Δoperator, Δoperator, bool>, IComparisonOperators<Δoperator, Δoperator, bool>, new() => lib_package.Add⁔<Δoperator>(ref n, v);
}
partial class libᴛStream {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Stream<Δin, Δout>> Push<Δin, Δout>(this ж<Stream<Δin, Δout>> Ꮡs, Δin v) => lib_package.Push⁔<Δin, Δout>(Ꮡs, v);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static slice<Δout> All<Δin, Δout>(this ref Stream<Δin, Δout> s) => lib_package.All⁔<Δin, Δout>(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String<Δin, Δout>(this Stream<Δin, Δout> s) => lib_package.String⁔<Δin, Δout>(s);
}
partial class libᴛΔclosed {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Set<T>(this ref Δclosed<T> c, T v) => lib_package.Set⁔<T>(ref c, v);
}
partial class libᴛΔfrom {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Next(this Δfrom f) => lib_package.Next⁔(f);
}
partial class libᴛΔnot {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static T Get<T>(this Δnot<T> n) => lib_package.Get⁔<T>(n);
}
partial class libᴛΔrune {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Do(this Δrune r) => lib_package.Do⁔(r);
}
// </MethodForwarders>
