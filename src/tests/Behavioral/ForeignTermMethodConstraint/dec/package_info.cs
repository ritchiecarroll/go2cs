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
using static go.ForeignTermMethodConstraint.dec_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e673b20466f726569676e5465726d4d6574686f64436f6e73747261696e742f6465632e496e74737d", "Twice_T")]
[assembly: GoInlineConstraintLift("Join", 0, "Join_T")]
[assembly: GoInlineConstraintLift("Max", 0, "Max_T")]
[assembly: GoInlineConstraintLift("Total", 0, "Total_T")]
[assembly: GoInlineConstraintLift("Twice", 0, "Twice_T")]
[assembly: GoTypeAlias("Wide", "go.ForeignTermMethodConstraint.num_package.Num")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(D32), typeof(Printed<D32>))]
[assembly: GoImplement(typeof(D32), typeof(Shown<D32>))]
[assembly: GoImplement(typeof(D32), typeof(Twice_T<D32>))]
[assembly: GoImplement(typeof(D64), typeof(Shown<D64>))]
[assembly: GoImplement(typeof(D64), typeof(Twice_T<D64>))]
[assembly: GoImplement<D32, Join_T<D32>>]
[assembly: GoImplement<D32, Max_T<D32>>]
[assembly: GoImplement<D32, Named>(Pointer = true)]
[assembly: GoImplement<D32, Scaled<D32>>]
[assembly: GoImplement<D32, Total_T<D32>>]
[assembly: GoImplement<D32, less<D32>>]
[assembly: GoImplement<D64, Join_T<D64>>]
[assembly: GoImplement<D64, Named>(Pointer = true)]
[assembly: GoImplement<D64, Scaled<D64>>]
[assembly: GoImplement<D64, Total_T<D64>>]
[assembly: GoImplement<D64, less<D64>>]
[assembly: GoImplement<Pair, Join_T<Pair>>]
[assembly: GoImplement<Pair, Named>(Pointer = true)]
[assembly: GoImplement<Pair, Total_T<Pair>>]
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
[assembly: GoPositionMap("dec.go", "dec.cs", "ADtegoKCgoKCgoKCgoKClrKClAAICOiClAAIBrgACgi6goKUAA4cAAgE6IKUAAgSoJTQpKCWwA==")]
// </GoSourcePositionMaps>

namespace go.ForeignTermMethodConstraint;

using static go.ForeignTermMethodConstraint.dec_package;

[GoPackage("dec")]
public static partial class dec_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface All<T> {}
    public partial interface Ints<ΔT> {}
    public partial interface Join_T<T> {}
    public partial interface Max_T<T> {}
    public partial interface Named {}
    public partial interface Num<T> {}
    public partial interface Number<T> {}
    public partial interface Printed<ΔT> {}
    public partial interface Scaled<T> {}
    public partial interface Shown<ΔT> {}
    public partial interface Total_T<T> {}
    public partial interface Twice_T<ΔT> {}
    public partial interface Types<ΔT> {}
    public partial interface Wides<ΔT> {}
    public partial interface less<T> {}
    public partial struct D32 {}
    public partial struct D64 {}
    public partial struct Pair {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸForeignTermMethodConstraintꓸnum() => builtin.initPackage(typeof(go.ForeignTermMethodConstraint.num_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface Join_TΔshape<TΔself, T> : NumΔshape<TΔself, T>, NamedΔshape<TΔself> {  }
    public interface Max_TΔshape<TΔself, T> : NumberΔshape<TΔself, T> {  }
    public interface NamedΔshape<T> { static abstract @string Name(T self); }
    public interface NumberΔshape<TΔself, T> { static abstract T Add(TΔself self, T p0); static abstract bool Less(TΔself self, T p0); static abstract @string ΔToString(TΔself self, int32 p0); }
    public interface NumΔshape<TΔself, T> { static abstract T Add(TΔself self, T p0); static abstract nint Sign(TΔself self); }
    public interface PrintedΔshape<T> { static abstract @string ΔToString(T self, int32 p0); }
    public interface Total_TΔshape<TΔself, T> { static abstract T Add(TΔself self, T p0); }
    public interface Twice_TΔshape<T> { static abstract @string Name(T self); }
    public interface lessΔshape<TΔself, T> { static abstract bool Less(TΔself self, T p0); }
    public readonly partial struct Join_TΔshapeDyn<TΔself, T> : Join_TΔshape<TΔself, T> { static global::System.Func<TΔself, T, T> ᴛAdd; public static T Add(TΔself self, T p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛAdd, typeof(TΔself), "Add")(self, p0); static global::System.Func<TΔself, @string> ᴛName; public static @string Name(TΔself self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(TΔself), "Name")(self); static global::System.Func<TΔself, nint> ᴛSign; public static nint Sign(TΔself self) => global::go.golib.GoShapeWitness.Bind(ref ᴛSign, typeof(TΔself), "Sign")(self); }
    public readonly partial struct Join_TΔshapeOf<TΔself, T> : Join_TΔshape<TΔself, T> where TΔself : Join_T<T> { public static T Add(TΔself self, T p0) => self.Add(p0); public static @string Name(TΔself self) => self.Name(); public static nint Sign(TΔself self) => self.Sign(); }
    public readonly partial struct Max_TΔshapeDyn<TΔself, T> : Max_TΔshape<TΔself, T> { static global::System.Func<TΔself, T, T> ᴛAdd; public static T Add(TΔself self, T p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛAdd, typeof(TΔself), "Add")(self, p0); static global::System.Func<TΔself, T, bool> ᴛLess; public static bool Less(TΔself self, T p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛLess, typeof(TΔself), "Less")(self, p0); static global::System.Func<TΔself, int32, @string> ᴛΔToString; public static @string ΔToString(TΔself self, int32 p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛΔToString, typeof(TΔself), "ΔToString")(self, p0); }
    public readonly partial struct Max_TΔshapeOf<TΔself, T> : Max_TΔshape<TΔself, T> where TΔself : Max_T<T> { public static T Add(TΔself self, T p0) => self.Add(p0); public static bool Less(TΔself self, T p0) => self.Less(p0); public static @string ΔToString(TΔself self, int32 p0) => self.ΔToString(p0); }
    public readonly partial struct NamedΔshapeOf<T> : NamedΔshape<T> where T : Named { public static @string Name(T self) => self.Name(); }
    public readonly partial struct NumberΔshapeOf<TΔself, T> : NumberΔshape<TΔself, T> where TΔself : Number<T> { public static T Add(TΔself self, T p0) => self.Add(p0); public static bool Less(TΔself self, T p0) => self.Less(p0); public static @string ΔToString(TΔself self, int32 p0) => self.ΔToString(p0); }
    public readonly partial struct NumΔshapeOf<TΔself, T> : NumΔshape<TΔself, T> where TΔself : Num<T> { public static T Add(TΔself self, T p0) => self.Add(p0); public static nint Sign(TΔself self) => self.Sign(); }
    public readonly partial struct PrintedΔshapeDyn<T> : PrintedΔshape<T> { static global::System.Func<T, int32, @string> ᴛΔToString; public static @string ΔToString(T self, int32 p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛΔToString, typeof(T), "ΔToString")(self, p0); }
    public readonly partial struct PrintedΔshapeOf<T> : PrintedΔshape<T> where T : Printed<T> { public static @string ΔToString(T self, int32 p0) => self.ΔToString(p0); }
    public readonly partial struct Total_TΔshapeDyn<TΔself, T> : Total_TΔshape<TΔself, T> { static global::System.Func<TΔself, T, T> ᴛAdd; public static T Add(TΔself self, T p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛAdd, typeof(TΔself), "Add")(self, p0); }
    public readonly partial struct Total_TΔshapeOf<TΔself, T> : Total_TΔshape<TΔself, T> where TΔself : Total_T<T> { public static T Add(TΔself self, T p0) => self.Add(p0); }
    public readonly partial struct Twice_TΔshapeDyn<T> : Twice_TΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct Twice_TΔshapeOf<T> : Twice_TΔshape<T> where T : Twice_T<T> { public static @string Name(T self) => self.Name(); }
    public readonly partial struct lessΔshapeDyn<TΔself, T> : lessΔshape<TΔself, T> { static global::System.Func<TΔself, T, bool> ᴛLess; public static bool Less(TΔself self, T p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛLess, typeof(TΔself), "Less")(self, p0); }
    public readonly partial struct lessΔshapeOf<TΔself, T> : lessΔshape<TΔself, T> where TΔself : less<T> { public static bool Less(TΔself self, T p0) => self.Less(p0); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(dec_package.D32)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class decᴛD32;
[GoMethodHost(typeof(dec_package.D64)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class decᴛD64;
[GoMethodHost(typeof(dec_package.Pair)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class decᴛPair;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class decᴛD32 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static D32 Add(this D32 d, D32 o) => dec_package.Add⁔(d, o);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Sign(this D32 d) => dec_package.Sign⁔(d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this D32 d) => dec_package.Name⁔(d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static D32 Scale(this D32 d, nint n) => dec_package.Scale⁔(d, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Less(this D32 d, D32 o) => dec_package.Less⁔(d, o);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string ΔToString(this D32 d, int32 s) => dec_package.ΔToString⁔(d, s);
}
partial class decᴛD64 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static D64 Add(this D64 d, D64 o) => dec_package.Add⁔(d, o);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Sign(this D64 d) => dec_package.Sign⁔(d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this D64 d) => dec_package.Name⁔(d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static D64 Scale(this D64 d, nint n) => dec_package.Scale⁔(d, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Less(this D64 d, D64 o) => dec_package.Less⁔(d, o);
}
partial class decᴛPair {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Pair Add(this Pair p, Pair o) => dec_package.Add⁔(p, o);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Sign(this Pair p) => dec_package.Sign⁔(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this Pair p) => dec_package.Name⁔(p);
}
// </MethodForwarders>
