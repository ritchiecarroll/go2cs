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
using loser = go.ForwarderWitnessUsing.loser_package;
using tree = go.ForwarderWitnessUsing.tree_package;
// </ImportedTypeAliases>

using go;
using static go.ForwarderWitnessUsing.index_package;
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
[assembly: GoPositionMap("counted.go", "counted.cs", "AA8UoJSg")]
[assembly: GoPositionMap("index.go", "index.cs", "ABUioJSygqag")]
[assembly: GoPositionMap("top.go", "top.cs", "ABUeoJSg")]
// </GoSourcePositionMaps>

namespace go.ForwarderWitnessUsing;

using static go.ForwarderWitnessUsing.index_package;
using loser = go.ForwarderWitnessUsing.loser_package;
using tree = go.ForwarderWitnessUsing.tree_package;

[GoPackage("index")]
public static partial class index_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Postings {}
    public partial interface scored {}
    [GoTypeArgs("T")] public partial struct Counted<T, TΔPostings, TΔloserꓸSequence> {}
    [GoTypeArgs("T")] public partial struct Merged<T, TΔPostings, TΔloserꓸSequence> {}
    [GoTypeArgs("T")] public partial struct Top<T, TΔscored, TΔtreeꓸRanked> {}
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
    public interface PostingsΔshape<T> { static abstract uint64 At(T self); static abstract bool Next(T self); }
    public interface scoredΔshape<T> { static abstract bool Next(T self); static abstract nint Rank(T self); }
    public readonly partial struct PostingsΔshapeDyn<T> : PostingsΔshape<T> { static global::System.Func<T, uint64> ᴛAt; public static uint64 At(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛAt, typeof(T), "At")(self); static global::System.Func<T, bool> ᴛNext; public static bool Next(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛNext, typeof(T), "Next")(self); }
    public readonly partial struct PostingsΔshapeOf<T> : PostingsΔshape<T> where T : Postings { public static uint64 At(T self) => self.At(); public static bool Next(T self) => self.Next(); }
    public readonly partial struct scoredΔshapeDyn<T> : scoredΔshape<T> { static global::System.Func<T, bool> ᴛNext; public static bool Next(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛNext, typeof(T), "Next")(self); static global::System.Func<T, nint> ᴛRank; public static nint Rank(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛRank, typeof(T), "Rank")(self); }
    public readonly partial struct scoredΔshapeOf<T> : scoredΔshape<T> where T : scored { public static bool Next(T self) => self.Next(); public static nint Rank(T self) => self.Rank(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(index_package.Counted<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class indexᴛCounted;
[GoMethodHost(typeof(index_package.Merged<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class indexᴛMerged;
[GoMethodHost(typeof(index_package.Top<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class indexᴛTop;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class indexᴛCounted {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Count<T, TΔPostings, TΔloserꓸSequence>(this ref Counted<T, TΔPostings, TΔloserꓸSequence> c) where TΔPostings : struct, PostingsΔshape<T> where TΔloserꓸSequence : struct, loser.SequenceΔshape<T, uint64> => index_package.Count⁔<T, TΔPostings, TΔloserꓸSequence>(ref c);
}
partial class indexᴛMerged {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 Sum<T, TΔPostings, TΔloserꓸSequence>(this ref Merged<T, TΔPostings, TΔloserꓸSequence> m) where TΔPostings : struct, PostingsΔshape<T> where TΔloserꓸSequence : struct, loser.SequenceΔshape<T, uint64> => index_package.Sum⁔<T, TΔPostings, TΔloserꓸSequence>(ref m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Err<T, TΔPostings, TΔloserꓸSequence>(this Merged<T, TΔPostings, TΔloserꓸSequence> m) where TΔPostings : struct, PostingsΔshape<T> where TΔloserꓸSequence : struct, loser.SequenceΔshape<T, uint64> => index_package.Err⁔<T, TΔPostings, TΔloserꓸSequence>(m);
}
partial class indexᴛTop {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Best<T, TΔscored, TΔtreeꓸRanked>(this ref Top<T, TΔscored, TΔtreeꓸRanked> t) where TΔscored : struct, scoredΔshape<T> where TΔtreeꓸRanked : struct, tree.loserꓸRankedΔshape<T> => index_package.Best⁔<T, TΔscored, TΔtreeꓸRanked>(ref t);
}
// </MethodForwarders>
