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
using static go.ConstraintHandedOn.lib_package;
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
[assembly: GoPositionMap("lib.go", "lib.cs", "ABoukJLAoqKClJTSgoKUlKD4kILCgpQ=")]
// </GoSourcePositionMaps>

namespace go.ConstraintHandedOn;

using static go.ConstraintHandedOn.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Named {}
    public partial interface Num<ΔT> {}
    public partial interface Ord<ΔT> {}
    public partial interface Sized {}
    [GoTypeArgs("T")] public partial struct Keep<T, TΔNamed> {}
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
    public interface NamedΔshape<T> { static abstract @string Name(T self); }
    public interface NumΔshape<T> { static abstract @string String(T self); }
    public interface OrdΔshape<T> { static abstract @string Name(T self); }
    public interface SizedΔshape<T> { static abstract @string Name(T self); static abstract nint Size(T self); }
    public readonly partial struct NamedΔshapeDyn<T> : NamedΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct NamedΔshapeOf<T> : NamedΔshape<T> where T : Named { public static @string Name(T self) => self.Name(); }
    public readonly partial struct NamedΔshapeViaOrd<T, W> : NamedΔshape<T> where W : struct, OrdΔshape<T> { public static @string Name(T self) => W.Name(self); }
    public readonly partial struct NamedΔshapeViaSized<T, W> : NamedΔshape<T> where W : struct, SizedΔshape<T> { public static @string Name(T self) => W.Name(self); }
    public readonly partial struct NumΔshapeDyn<T> : NumΔshape<T> { static global::System.Func<T, @string> ᴛString; public static @string String(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛString, typeof(T), "String")(self); }
    public readonly partial struct NumΔshapeOf<T> : NumΔshape<T> where T : Num<T> { public static @string String(T self) => self.String(); }
    public readonly partial struct OrdΔshapeDyn<T> : OrdΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct OrdΔshapeOf<T> : OrdΔshape<T> where T : Ord<T> { public static @string Name(T self) => self.Name(); }
    public readonly partial struct SizedΔshapeDyn<T> : SizedΔshape<T> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); static global::System.Func<T, nint> ᴛSize; public static nint Size(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛSize, typeof(T), "Size")(self); }
    public readonly partial struct SizedΔshapeOf<T> : SizedΔshape<T> where T : Sized { public static @string Name(T self) => self.Name(); public static nint Size(T self) => self.Size(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Keep<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛKeep;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛKeep {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Add<T, TΔNamed>(this ref Keep<T, TΔNamed> k, T v) where TΔNamed : struct, NamedΔshape<T> => lib_package.Add⁔<T, TΔNamed>(ref k, v);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string /*s*/ All<T, TΔNamed>(this Keep<T, TΔNamed> k) where TΔNamed : struct, NamedΔshape<T> => lib_package.All⁔<T, TΔNamed>(k);
}
// </MethodForwarders>
