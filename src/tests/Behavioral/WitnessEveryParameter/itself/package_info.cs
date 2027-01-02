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
using static go.WitnessEveryParameter.itself_package;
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
[assembly: GoInlineConstraintLift("list", 1, "list_PT")]
[assembly: GoInlineConstraintLift("sum", 1, "sum_PT")]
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

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(node))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("itself.go", "itself.cs", "AAsWgpKggKKgogAIBNqCgpQAChTSgoKCpoKCpqaygoKCgpSUAA8Q0oKUqIKCgoKCgg==", "38-42:1")]
// </GoSourcePositionMaps>

namespace go.WitnessEveryParameter;

using static go.WitnessEveryParameter.itself_package;

[GoPackage("itself")]
public static partial class itself_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface list_PT<T, PT> {}
    internal partial interface sum_PT<T, PT> {}
    [GoTypeArgs("T", "*T")] internal partial struct list<T, PTΔlist_PT> {}
    internal partial struct node {}
    public partial interface Linked<T, PT> {}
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
    internal interface list_PTΔshape<TΔself, T, PT> { static abstract PT Next(TΔself self); }
    internal interface sum_PTΔshape<TΔself, T, PT> { static abstract PT Next(TΔself self); static abstract nint Val(TΔself self); }
    internal readonly partial struct nodeжLinkedΔshape : LinkedΔshape<ж<node>, node, ж<node>> { public static slice<ж<node>> All(ж<node> self) => self.All(); public static void Each(ж<node> self, Action<ж<node>> p0) => self.Each(p0); public static ж<node> Link(ж<node> self, ж<node> p0) => self.Link(p0); }
    internal readonly partial struct nodeжlist_PTΔshape : list_PTΔshape<ж<node>, node, ж<node>> { public static ж<node> Next(ж<node> self) => self.Next(); }
    internal readonly partial struct nodeжsum_PTΔshape : sum_PTΔshape<ж<node>, node, ж<node>> { public static ж<node> Next(ж<node> self) => self.Next(); public static nint Val(ж<node> self) => self.Val(); }
    public interface LinkedΔshape<TΔself, T, PT> { static abstract slice<PT> All(TΔself self); static abstract void Each(TΔself self, Action<PT> p0); static abstract PT Link(TΔself self, PT p0); }
    public readonly partial struct LinkedΔshapeOf<TΔself, T, PT> : LinkedΔshape<TΔself, T, PT> where TΔself : Linked<T, PT> { public static slice<PT> All(TΔself self) => self.All(); public static void Each(TΔself self, Action<PT> p0) => self.Each(p0); public static PT Link(TΔself self, PT p0) => self.Link(p0); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(itself_package.list<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class itselfᴛlist;
[GoMethodHost(typeof(itself_package.node)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class itselfᴛnode;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class itselfᴛlist {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static nint /*n*/ Len<T, PTΔlist_PT>(this list<T, PTΔlist_PT> l) /* where PT : list_PT<T, PT> (erased: PT renders as ж<T>) */ where PTΔlist_PT : struct, list_PTΔshape<ж<T>, T, ж<T>> => itself_package.Len⁔<T, PTΔlist_PT>(l);
}
partial class itselfᴛnode {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<node> Next(this ref node n) => itself_package.Next⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Val(this ref node n) => itself_package.Val⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<node> Link(this ж<node> Ꮡn, ж<node> Ꮡm) => itself_package.Link⁔(Ꮡn, Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<ж<node>> All(this ж<node> Ꮡn) => itself_package.All⁔(Ꮡn);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void Each(this ж<node> Ꮡn, Action<ж<node>> f) => itself_package.Each⁔(Ꮡn, f);
}
// </MethodForwarders>
