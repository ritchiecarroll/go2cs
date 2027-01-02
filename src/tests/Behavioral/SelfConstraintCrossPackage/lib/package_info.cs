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
using static go.SelfConstraintCrossPackage.lib_package;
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
[assembly: GoImplement<Node, Report>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Node))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("lib.go", "lib.cs", "ABMaooKCuJCU0oKUpsKCgpSmwoKClOyCgqaigoKCgoKUAAwclIKCgoKCgg==")]
// </GoSourcePositionMaps>

namespace go.SelfConstraintCrossPackage;

using static go.SelfConstraintCrossPackage.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Lesser<T> {}
    public partial interface Report {}
    public partial interface Tree<N> {}
    public partial struct Counted<T> {}
    [GoTypeArgs("T")] public partial struct Heap<T, TΔLesser> {}
    public partial struct Node {}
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
    public interface LesserΔshape<TΔself, T> { static abstract bool Less(TΔself self, T p0); }
    public interface TreeΔshape<T, N> { static abstract slice<N> Children(T self); static abstract nint Weight(T self); }
    public readonly partial struct LesserΔshapeDyn<TΔself, T> : LesserΔshape<TΔself, T> { static global::System.Func<TΔself, T, bool> ᴛLess; public static bool Less(TΔself self, T p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛLess, typeof(TΔself), "Less")(self, p0); }
    public readonly partial struct LesserΔshapeOf<TΔself, T> : LesserΔshape<TΔself, T> where TΔself : Lesser<T> { public static bool Less(TΔself self, T p0) => self.Less(p0); }
    public readonly partial struct TreeΔshapeDyn<T, N> : TreeΔshape<T, N> { static global::System.Func<T, slice<N>> ᴛChildren; public static slice<N> Children(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛChildren, typeof(T), "Children")(self); static global::System.Func<T, nint> ᴛWeight; public static nint Weight(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛWeight, typeof(T), "Weight")(self); }
    public readonly partial struct TreeΔshapeOf<T, N> : TreeΔshape<T, N> where T : Tree<N> { public static slice<N> Children(T self) => self.Children(); public static nint Weight(T self) => self.Weight(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Counted<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛCounted;
[GoMethodHost(typeof(lib_package.Heap<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛHeap;
[GoMethodHost(typeof(lib_package.Node)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛNode;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛCounted {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Less<T>(this ref Counted<T> c, T _) => lib_package.Less⁔<T>(ref c, _);
}
partial class libᴛHeap {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Push<T, TΔLesser>(this ref Heap<T, TΔLesser> h, T v) where TΔLesser : struct, LesserΔshape<T, T> => lib_package.Push⁔<T, TΔLesser>(ref h, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static T Top<T, TΔLesser>(this ref Heap<T, TΔLesser> h) where TΔLesser : struct, LesserΔshape<T, T> => lib_package.Top⁔<T, TΔLesser>(ref h);
}
partial class libᴛNode {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Say(this ref Node n, @string s) => lib_package.Say⁔(ref n, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void @sealed(this ref Node n) => lib_package.sealed⁔(ref n);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Run(this ref Node n, @string name, Action<ж<Node>> f) => lib_package.Run⁔(ref n, name, f);
}
// </MethodForwarders>
