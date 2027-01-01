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
using static go.EqualInlineConstraints.lib_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b4944282920737472696e673b207e696e747d", "IDs_T")]
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e677d", "Named_T")]
[assembly: GoInlineConstraintLift("Back", 0, "Conv_B")]
[assembly: GoInlineConstraintLift("Box", 0, "add_T")]
[assembly: GoInlineConstraintLift("Conv", 1, "Conv_B")]
[assembly: GoInlineConstraintLift("IDs", 0, "IDs_T")]
[assembly: GoInlineConstraintLift("Named", 0, "Named_T")]
[assembly: GoInlineConstraintLift("Pair", 0, "next_T")]
[assembly: GoInlineConstraintLift("Sum", 0, "add_T")]
[assembly: GoInlineConstraintLift("Turn", 0, "Conv_B")]
[assembly: GoInlineConstraintLift("add", 0, "add_T")]
[assembly: GoInlineConstraintLift("conv", 1, "Conv_B")]
[assembly: GoInlineConstraintLift("idOf", 0, "IDs_T")]
[assembly: GoInlineConstraintLift("nameOf", 0, "Named_T")]
[assembly: GoInlineConstraintLift("next", 0, "next_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(Named<,>), typeof(Named_T))]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "AA0MkJbSooKUpgAICpD0uAAJEKAAExqQlJCUkJaQAAsKkJSQAA4OuKag")]
// </GoSourcePositionMaps>

namespace go.EqualInlineConstraints;

using static go.EqualInlineConstraints.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface num<ΔT> {}
    public partial interface Conv_B<A, B> {}
    public partial interface IDs_T<ΔT> {}
    public partial interface Named_T {}
    public partial interface add_T<T> {}
    public partial interface next_T<T> {}
    [GoTypeArgs("B", "A")] [GoValueClone("ΔA", "ΔB")] public partial struct Back<B, A, BΔConv_B> {}
    [GoTypeArgs("T")] [GoValueClone("V")] public partial struct Box<T, TΔadd_T> {}
    [GoTypeArgs("A", "B")] [GoValueClone("ΔA", "ΔB")] public partial struct Conv<A, B, BΔConv_B> {}
    [GoTypeArgs("T")] public partial struct IDs<T, TΔIDs_T> {}
    [GoTypeArgs("T")] [GoValueClone("V")] public partial struct Named<T, TΔNamed_T> {}
    [GoTypeArgs("T")] public partial struct Pair<T, TΔnext_T> {}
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
    public interface Conv_BΔshape<T, A, B> { static abstract B From(T self, A p0); }
    public interface IDs_TΔshape<T> { static abstract @string ID(T self); }
    public interface Named_TΔshape<T> { static abstract @string Name(T self); }
    public interface add_TΔshape<TΔself, T> { static abstract T Add(TΔself self, T p0); }
    public interface next_TΔshape<TΔself, T> { static abstract T Add(TΔself self, T p0); }
    public readonly partial struct Conv_BΔshapeDyn<T, A, B> : Conv_BΔshape<T, A, B> { static global::System.Func<T, A, B> ᴛFrom; public static B From(T self, A p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛFrom, typeof(T), "From")(self, p0); }
    public readonly partial struct Conv_BΔshapeOf<T, A, B> : Conv_BΔshape<T, A, B> where T : Conv_B<A, B> { public static B From(T self, A p0) => self.From(p0); }
    public readonly partial struct IDs_TΔshapeDyn<T> : IDs_TΔshape<T> { static global::System.Func<T, @string> ᴛID; public static @string ID(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛID, typeof(T), "ID")(self); }
    public readonly partial struct IDs_TΔshapeOf<T> : IDs_TΔshape<T> where T : IDs_T<T> { public static @string ID(T self) => self.ID(); }
    public readonly partial struct Named_TΔshapeDyn<T> : Named_TΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct Named_TΔshapeOf<T> : Named_TΔshape<T> where T : Named_T { public static @string Name(T self) => self.Name(); }
    public readonly partial struct add_TΔshapeDyn<TΔself, T> : add_TΔshape<TΔself, T> { static global::System.Func<TΔself, T, T> ᴛAdd; public static T Add(TΔself self, T p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛAdd, typeof(TΔself), "Add")(self, p0); }
    public readonly partial struct add_TΔshapeOf<TΔself, T> : add_TΔshape<TΔself, T> where TΔself : add_T<T> { public static T Add(TΔself self, T p0) => self.Add(p0); }
    public readonly partial struct next_TΔshapeDyn<TΔself, T> : next_TΔshape<TΔself, T> { static global::System.Func<TΔself, T, T> ᴛAdd; public static T Add(TΔself self, T p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛAdd, typeof(TΔself), "Add")(self, p0); }
    public readonly partial struct next_TΔshapeOf<TΔself, T> : next_TΔshape<TΔself, T> where TΔself : next_T<T> { public static T Add(TΔself self, T p0) => self.Add(p0); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Back<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛBack;
[GoMethodHost(typeof(lib_package.Box<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛBox;
[GoMethodHost(typeof(lib_package.Conv<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛConv;
[GoMethodHost(typeof(lib_package.IDs<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛIDs;
[GoMethodHost(typeof(lib_package.Named<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛNamed;
[GoMethodHost(typeof(lib_package.Pair<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛPair;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛBack {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static B Do<B, A, BΔConv_B>(this Back<B, A, BΔConv_B> c) where BΔConv_B : struct, Conv_BΔshape<B, A, B> => lib_package.Do⁔<B, A, BΔConv_B>(c);
}
partial class libᴛBox {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Grow<T, TΔadd_T>(this ref Box<T, TΔadd_T> b, T x) where TΔadd_T : struct, add_TΔshape<T, T> => lib_package.Grow⁔<T, TΔadd_T>(ref b, x);
}
partial class libᴛConv {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static B Do<A, B, BΔConv_B>(this Conv<A, B, BΔConv_B> c) where BΔConv_B : struct, Conv_BΔshape<B, A, B> => lib_package.Do⁔<A, B, BΔConv_B>(c);
}
partial class libᴛIDs {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string ID<T, TΔIDs_T>(this IDs<T, TΔIDs_T> n) where T : /* interface{~int} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new() where TΔIDs_T : struct, IDs_TΔshape<T> => lib_package.ID⁔<T, TΔIDs_T>(n);
}
partial class libᴛNamed {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string Name<T, TΔNamed_T>(this Named<T, TΔNamed_T> n) where TΔNamed_T : struct, Named_TΔshape<T> => lib_package.Name⁔<T, TΔNamed_T>(n);
}
partial class libᴛPair {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static T Sum<T, TΔnext_T>(this Pair<T, TΔnext_T> p) where T : /* num */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new() where TΔnext_T : struct, next_TΔshape<T, T> => lib_package.Sum⁔<T, TΔnext_T>(p);
}
// </MethodForwarders>
