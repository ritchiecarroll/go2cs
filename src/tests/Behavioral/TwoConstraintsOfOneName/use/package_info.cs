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
using aapi = go.TwoConstraintsOfOneName.a.api_package;
using bapi = go.TwoConstraintsOfOneName.b.api_package;
// </ImportedTypeAliases>

using go;
using static go.TwoConstraintsOfOneName.use_package;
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
[assembly: GoPositionMap("use.go", "use.cs", "ABQYkIKQlKKUouqClIKC", "29-29:1;29-29:2")]
// </GoSourcePositionMaps>

namespace go.TwoConstraintsOfOneName;

using static go.TwoConstraintsOfOneName.use_package;
using aapi = go.TwoConstraintsOfOneName.a.api_package;
using bapi = go.TwoConstraintsOfOneName.b.api_package;

[GoPackage("use")]
public static partial class use_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct item {}
    [GoTypeArgs("T")] public partial struct Lister<T, TΔObject> {}
    [GoTypeArgs("T")] public partial struct ListerB<T, TΔObject> {}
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
    internal readonly partial struct itemжTwoConstraintsOfOneName_a_apiꓸObjectΔshape : TwoConstraintsOfOneName_a_apiꓸObjectΔshape<ж<item>> { public static @string Namea(ж<item> self) => self.Namea(); }
    internal readonly partial struct itemжTwoConstraintsOfOneName_b_apiꓸObjectΔshape : TwoConstraintsOfOneName_b_apiꓸObjectΔshape<ж<item>> { public static @string Nameb(ж<item> self) => self.Nameb(); }
    public interface TwoConstraintsOfOneName_a_apiꓸObjectΔshape<T> { static abstract @string Namea(T self); }
    public interface TwoConstraintsOfOneName_b_apiꓸObjectΔshape<T> { static abstract @string Nameb(T self); }
    public readonly partial struct TwoConstraintsOfOneName_a_apiꓸObjectΔshapeDyn<T> : TwoConstraintsOfOneName_a_apiꓸObjectΔshape<T> { static global::System.Func<T, @string> ᴛNamea; public static @string Namea(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛNamea, typeof(T), "Namea")(self); }
    public readonly partial struct TwoConstraintsOfOneName_a_apiꓸObjectΔshapeOf<T> : TwoConstraintsOfOneName_a_apiꓸObjectΔshape<T> where T : go.TwoConstraintsOfOneName.a.api_package.Object { public static @string Namea(T self) => self.Namea(); }
    public readonly partial struct TwoConstraintsOfOneName_b_apiꓸObjectΔshapeDyn<T> : TwoConstraintsOfOneName_b_apiꓸObjectΔshape<T> { static global::System.Func<T, @string> ᴛNameb; public static @string Nameb(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛNameb, typeof(T), "Nameb")(self); }
    public readonly partial struct TwoConstraintsOfOneName_b_apiꓸObjectΔshapeOf<T> : TwoConstraintsOfOneName_b_apiꓸObjectΔshape<T> where T : go.TwoConstraintsOfOneName.b.api_package.Object { public static @string Nameb(T self) => self.Nameb(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(use_package.Lister<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class useᴛLister;
[GoMethodHost(typeof(use_package.ListerB<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class useᴛListerB;
[GoMethodHost(typeof(use_package.item)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class useᴛitem;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class useᴛLister {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string First<T, TΔObject>(this Lister<T, TΔObject> l) where TΔObject : struct, TwoConstraintsOfOneName_a_apiꓸObjectΔshape<T> => use_package.First⁔<T, TΔObject>(l);
}
partial class useᴛListerB {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string First<T, TΔObject>(this ListerB<T, TΔObject> l) where TΔObject : struct, TwoConstraintsOfOneName_b_apiꓸObjectΔshape<T> => use_package.First⁔<T, TΔObject>(l);
}
partial class useᴛitem {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Namea(this ref item i) => use_package.Namea⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Nameb(this ref item i) => use_package.Nameb⁔(ref i);
}
// </MethodForwarders>
