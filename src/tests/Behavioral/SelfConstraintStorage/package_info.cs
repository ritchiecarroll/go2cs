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
using static go.main_package;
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
[assembly: GoInlineConstraintLift("OrderedSet", 0, "OrderedSet_E")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<OrderedSet<ж<when>, whenжOrderedSet_EΔshape, whenжComparerΔshape>, Set<ж<when>>>(Pointer = true)]
[assembly: GoImplement<money, Comparer<money>>]
[assembly: GoImplement<node, Lesser<node>>(ConstraintProxy = true)]
[assembly: GoImplement<num, Lesser<num>>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Graph<,,,>))]
[assembly: GoFieldAccess(typeof(OrderedSet<,,>))]
[assembly: GoFieldAccess(typeof(Vertex))]
[assembly: GoFieldAccess(typeof(methodNode<,>))]
[assembly: GoFieldAccess(typeof(node))]
[assembly: GoFieldAccess(typeof(tree<,>))]
[assembly: GoFieldAccess(typeof(when))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("funcs.go", "funcs.cs", "AAgOgpTApNKClKbSgpSmoKTSgoKmpsKCuoKCgpSCgICSgoCSlLKClIKCgpSigoI=", "26-26:1;45-45:1;47-47:2;50-50:3;52-52:4;56-56:5;57-57:6")]
[assembly: GoPositionMap("graph.go", "graph.cs", "ABQWsqbSgoKUAAcQ2JSCgoKCgpQ=")]
[assembly: GoPositionMap("main.go", "main.cs", "AAQYgoKCgoI=")]
[assembly: GoPositionMap("slices.go", "slices.cs", "6qKCooKmpqKCgsqUgoK60qKCpsqUgoKCgoKCgoCSgoKC", "52-52:1")]
[assembly: GoPositionMap("storage.go", "storage.cs", "AA4SoAAJDsKClKaQ2JCUgoKCgoKCgoKygoKkgoKCgoKCgoKSgoI=")]
[assembly: GoPositionMap("trees.go", "trees.cs", "ABom0oKUpLS0ppCUooC2wgAPFqCU0oKUgpSCpqAABxCCgICAgoKQ6qDolIKCspSAgICAgoKCkIKCgoKClIKCgoCAgICCgpCC", "35-35:1;72-74:1;90-93:1;103-105:2")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;

[GoPackage("main")]
[GoTestMatchingConsoleOutput]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoTypeArgs("E")] [GoValueClone("value")] internal partial struct methodNode<E, EΔComparer> {}
    internal partial struct money {}
    internal partial struct node {}
    internal partial struct num {}
    [GoValueClone("a", "b")] internal partial struct pair<T> {}
    [GoTypeArgs("T")] [GoValueClone("root")] internal partial struct tree<T, TΔLesser> {}
    internal partial struct when {}
    public partial interface Comparer<T> {}
    public partial interface EdgeC<Node> {}
    public partial interface Lesser<T> {}
    public partial interface NodeC<Edge> {}
    public partial interface OrderedSet_E<E> {}
    public partial interface Set<E> {}
    public partial struct FromTo {}
    [GoTypeArgs("Node", "Edge")] public partial struct Graph<Node, Edge, NodeΔNodeC, EdgeΔEdgeC> {}
    [GoTypeArgs("E")] public partial struct MethodTree<E, EΔComparer> {}
    [GoBoxViews] [GoTypeArgs("E")] public partial struct OrderedSet<E, EΔOrderedSet_E, EΔComparer> {}
    public partial struct Vertex {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸiter() => builtin.initPackage(typeof(iter_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal readonly partial struct nodeжLesserΔshape : LesserΔshape<ж<node>, ж<node>> { public static bool Less(ж<node> self, ж<node> p0) => self.Less(p0); }
    internal readonly partial struct whenжComparerΔshape : ComparerΔshape<ж<when>, ж<when>> { public static nint Compare(ж<when> self, ж<when> p0) => self.Compare(p0); }
    internal readonly partial struct whenжOrderedSet_EΔshape : OrderedSet_EΔshape<ж<when>, ж<when>> { public static nint Compare(ж<when> self, ж<when> p0) => self.Compare(p0); }
    public interface ComparerΔshape<TΔself, T> { static abstract nint Compare(TΔself self, T p0); }
    public interface EdgeCΔshape<T, Node> { static abstract (Node, Node) Nodes(T self); }
    public interface LesserΔshape<TΔself, T> { static abstract bool Less(TΔself self, T p0); }
    public interface NodeCΔshape<T, Edge> { static abstract slice<Edge> Edges(T self); }
    public interface OrderedSet_EΔshape<T, E> : ComparerΔshape<T, E> {  }
    public readonly partial struct ComparerΔshapeOf<TΔself, T> : ComparerΔshape<TΔself, T> where TΔself : Comparer<T> { public static nint Compare(TΔself self, T p0) => self.Compare(p0); }
    public readonly partial struct EdgeCΔshapeOf<T, Node> : EdgeCΔshape<T, Node> where T : EdgeC<Node> { public static (Node, Node) Nodes(T self) => self.Nodes(); }
    public readonly partial struct FromToжEdgeCΔshape : EdgeCΔshape<ж<FromTo>, ж<Vertex>> { public static (ж<Vertex>, ж<Vertex>) Nodes(ж<FromTo> self) => self.Nodes(); }
    public readonly partial struct LesserΔshapeOf<TΔself, T> : LesserΔshape<TΔself, T> where TΔself : Lesser<T> { public static bool Less(TΔself self, T p0) => self.Less(p0); }
    public readonly partial struct NodeCΔshapeOf<T, Edge> : NodeCΔshape<T, Edge> where T : NodeC<Edge> { public static slice<Edge> Edges(T self) => self.Edges(); }
    public readonly partial struct OrderedSet_EΔshapeOf<T, E> : OrderedSet_EΔshape<T, E> where T : OrderedSet_E<E> { public static nint Compare(T self, E p0) => self.Compare(p0); }
    public readonly partial struct VertexжNodeCΔshape : NodeCΔshape<ж<Vertex>, ж<FromTo>> { public static slice<ж<FromTo>> Edges(ж<Vertex> self) => self.Edges(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.tree<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛtree;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛtree {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static T min<T, TΔLesser>(this ref tree<T, TΔLesser> t, T v) where TΔLesser : struct, LesserΔshape<T, T> => main_package.min⁔<T, TΔLesser>(ref t, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (T, T) both<T, TΔLesser>(this ref tree<T, TΔLesser> t) where TΔLesser : struct, LesserΔshape<T, T> => main_package.both⁔<T, TΔLesser>(ref t);
}
// </MethodForwarders>
