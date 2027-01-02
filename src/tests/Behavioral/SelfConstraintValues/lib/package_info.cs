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
using meet = go.SelfConstraintValues.meet_package;
// </ImportedTypeAliases>

using go;
using static go.SelfConstraintValues.lib_package;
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
[assembly: GoImplement<Cents, Comparer<Cents>>]
[assembly: GoImplement<Money, Comparer<Money>>]
[assembly: GoImplement<Money, go.SelfConstraintValues.meet_package.Meeter<Money>>]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "ABESwoKClKaigqKCpqbSgpTM2JSCgpQACQ6gAAgKkPqQ")]
// </GoSourcePositionMaps>

namespace go.SelfConstraintValues;

using static go.SelfConstraintValues.lib_package;
using meet = go.SelfConstraintValues.meet_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Comparer<T> {}
    public partial struct Cents {}
    [GoTypeArgs("E")] [GoValueClone("V")] public partial struct Low<E, EΔMeeter> {}
    public partial struct Money {}
    public partial struct Ref {}
    [GoTypeArgs("E")] public partial struct Source<E, EΔComparer> {}
    [GoTypeArgs("E")] public partial struct Tree<E, EΔComparer> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface ComparerΔshape<TΔself, T> { static abstract nint Compare(TΔself self, T p0); }
    public interface meetꓸMeeterΔshape<TΔself, T> { static abstract T Meet(TΔself self, T p0); }
    public readonly partial struct ComparerΔshapeDyn<TΔself, T> : ComparerΔshape<TΔself, T> { static global::System.Func<TΔself, T, nint> ᴛCompare; public static nint Compare(TΔself self, T p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛCompare, typeof(TΔself), "Compare")(self, p0); }
    public readonly partial struct ComparerΔshapeOf<TΔself, T> : ComparerΔshape<TΔself, T> where TΔself : Comparer<T> { public static nint Compare(TΔself self, T p0) => self.Compare(p0); }
    public readonly partial struct meetꓸMeeterΔshapeDyn<TΔself, T> : meetꓸMeeterΔshape<TΔself, T> { static global::System.Func<TΔself, T, T> ᴛMeet; public static T Meet(TΔself self, T p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛMeet, typeof(TΔself), "Meet")(self, p0); }
    public readonly partial struct meetꓸMeeterΔshapeOf<TΔself, T> : meetꓸMeeterΔshape<TΔself, T> where TΔself : go.SelfConstraintValues.meet_package.Meeter<T> { public static T Meet(TΔself self, T p0) => self.Meet(p0); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Cents)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛCents;
[GoMethodHost(typeof(lib_package.Low<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛLow;
[GoMethodHost(typeof(lib_package.Money)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛMoney;
[GoMethodHost(typeof(lib_package.Ref)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛRef;
[GoMethodHost(typeof(lib_package.Source<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛSource;
[GoMethodHost(typeof(lib_package.Tree<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛTree;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛCents {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Compare(this Cents a, Cents b) => lib_package.Compare⁔(a, b);
}
partial class libᴛLow {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Meet<E, EΔMeeter>(this ref Low<E, EΔMeeter> l, E e) where EΔMeeter : struct, meetꓸMeeterΔshape<E, E> => lib_package.Meet⁔<E, EΔMeeter>(ref l, e);
}
partial class libᴛMoney {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Compare(this Money a, Money b) => lib_package.Compare⁔(a, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Money Meet(this Money a, Money b) => lib_package.Meet⁔(a, b);
}
partial class libᴛRef {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Compare(this ref Ref a, ж<Ref> Ꮡb) => lib_package.Compare⁔(ref a, Ꮡb);
}
partial class libᴛSource {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static E Bigger<E, EΔComparer>(this Source<E, EΔComparer> s) where EΔComparer : struct, ComparerΔshape<E, E> => lib_package.Bigger⁔<E, EΔComparer>(s);
}
partial class libᴛTree {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Insert<E, EΔComparer>(this ref Tree<E, EΔComparer> t, E v) where EΔComparer : struct, ComparerΔshape<E, E> => lib_package.Insert⁔<E, EΔComparer>(ref t, v);
}
// </MethodForwarders>
