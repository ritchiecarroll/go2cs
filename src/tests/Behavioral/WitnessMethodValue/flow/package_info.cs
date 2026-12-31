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
using static go.WitnessMethodValue.flow_package;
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
[assembly: GoTypeAlias("Scores", "go.WitnessMethodValue.flow_package.MapLattice<go.@string, nint, go.WitnessMethodValue.flow_package.Highest, go.WitnessMethodValue.flow_package.SemilatticeΔshapeOf<go.WitnessMethodValue.flow_package.Highest, nint>>")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<Highest, Semilattice<nint>>]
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
[assembly: GoPositionMap("flow.go", "flow.cs", "ABUkoqjAtqC2kMqCgpyCggAHFKKClKKStg==")]
// </GoSourcePositionMaps>

namespace go.WitnessMethodValue;

using static go.WitnessMethodValue.flow_package;

[GoPackage("flow")]
public static partial class flow_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Semilattice<E> {}
    public partial interface Slot {}
    public partial struct Highest {}
    [GoTypeArgs("K", "E", "L")] [GoValueClone("l")] public partial struct MapLattice<K, E, L, LΔSemilattice> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸmaps() => builtin.initPackage(typeof(maps_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface SemilatticeΔshape<T, E> { static abstract bool ΔEquals(T self, E a, E b); static abstract E Ident(T self); static abstract E Merge(T self, E a, E b); }
    public interface SlotΔshape<T> { static abstract (@string, nint) Log(T self, @string sep, params global::go.variadic<nint> parts); static abstract @string Name(T self); }
    public readonly partial struct SemilatticeΔshapeDyn<T, E> : SemilatticeΔshape<T, E> { static global::System.Func<T, E, E, bool> ᴛΔEquals; public static bool ΔEquals(T self, E a, E b) => global::go.golib.GoShapeWitness.Bind(ref ᴛΔEquals, typeof(T), "ΔEquals")(self, a, b); static global::System.Func<T, E> ᴛIdent; public static E Ident(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛIdent, typeof(T), "Ident")(self); static global::System.Func<T, E, E, E> ᴛMerge; public static E Merge(T self, E a, E b) => global::go.golib.GoShapeWitness.Bind(ref ᴛMerge, typeof(T), "Merge")(self, a, b); }
    public readonly partial struct SemilatticeΔshapeOf<T, E> : SemilatticeΔshape<T, E> where T : Semilattice<E> { public static bool ΔEquals(T self, E a, E b) => self.ΔEquals(a, b); public static E Ident(T self) => self.Ident(); public static E Merge(T self, E a, E b) => self.Merge(a, b); }
    public readonly partial struct SlotΔshapeDyn<T> : SlotΔshape<T> { static global::go.Funcꓸꓸꓸ<T, @string, nint, (@string, nint)> ᴛLog; public static (@string, nint) Log(T self, @string sep, params global::go.variadic<nint> parts) => global::go.golib.GoShapeWitness.Bind(ref ᴛLog, typeof(T), "Log")(self, sep, parts); static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct SlotΔshapeOf<T> : SlotΔshape<T> where T : Slot { public static (@string, nint) Log(T self, @string sep, params global::go.variadic<nint> parts) => self.Log(sep, parts); public static @string Name(T self) => self.Name(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(flow_package.Highest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class flowᴛHighest;
[GoMethodHost(typeof(flow_package.MapLattice<,,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class flowᴛMapLattice;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class flowᴛHighest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Ident(this Highest _) => flow_package.Ident⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool ΔEquals(this Highest _, nint a, nint b) => flow_package.ΔEquals⁔(_, a, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Merge(this Highest _, nint a, nint b) => flow_package.Merge⁔(_, a, b);
}
partial class flowᴛMapLattice {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool ΔEquals<K, E, L, LΔSemilattice>(this MapLattice<K, E, L, LΔSemilattice> m, map<K, E> a, map<K, E> b) where LΔSemilattice : struct, SemilatticeΔshape<L, E> => flow_package.ΔEquals⁔<K, E, L, LΔSemilattice>(m, a, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Func<E, E, E> Merge<K, E, L, LΔSemilattice>(this ref MapLattice<K, E, L, LΔSemilattice> m) where LΔSemilattice : struct, SemilatticeΔshape<L, E> => flow_package.Merge⁔<K, E, L, LΔSemilattice>(ref m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Replace<K, E, L, LΔSemilattice>(this ref MapLattice<K, E, L, LΔSemilattice> m, L l) where LΔSemilattice : struct, SemilatticeΔshape<L, E> => flow_package.Replace⁔<K, E, L, LΔSemilattice>(ref m, l);
}
// </MethodForwarders>
