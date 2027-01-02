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
using api = go.UnnamedConstraintParameter.api_package;
// </ImportedTypeAliases>

using go;
using static go.UnnamedConstraintParameter.over_package;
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
[assembly: GoPositionMap("over.go", "over.cs", "AAgU0KLAoqCS0IAACAjAgKLCgpSUkJLQ")]
// </GoSourcePositionMaps>

namespace go.UnnamedConstraintParameter;

using static go.UnnamedConstraintParameter.over_package;
using api = go.UnnamedConstraintParameter.api_package;

[GoPackage("over")]
public static partial class over_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoTypeArgs("T", "U")] public partial struct Reg<T, U, TΔFree> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸUnnamedConstraintParameterꓸapi() => builtin.initPackage(typeof(go.UnnamedConstraintParameter.api_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface apiꓸFreeΔshape<T, U> { static abstract @string Name(T self); }
    public interface apiꓸHidΔshape<T, U> {  }
    public interface apiꓸMarkerΔshape<T, U> { static abstract @string Name(T self); }
    public interface apiꓸNumΔshape<T, U> { static abstract @string Name(T self); }
    public interface fmtꓸStringerΔshape<T> { static abstract @string String(T self); }
    public readonly partial struct apiꓸFreeΔshapeDyn<T, U> : apiꓸFreeΔshape<T, U> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct apiꓸFreeΔshapeOf<T, U> : apiꓸFreeΔshape<T, U> where T : go.UnnamedConstraintParameter.api_package.Free<U> { public static @string Name(T self) => self.Name(); }
    public readonly partial struct apiꓸHidΔshapeDyn<T, U> : apiꓸHidΔshape<T, U> {  }
    public readonly partial struct apiꓸHidΔshapeOf<T, U> : apiꓸHidΔshape<T, U> where T : go.UnnamedConstraintParameter.api_package.Hid<U> {  }
    public readonly partial struct apiꓸMarkerΔshapeDyn<T, U> : apiꓸMarkerΔshape<T, U> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct apiꓸMarkerΔshapeOf<T, U> : apiꓸMarkerΔshape<T, U> where T : go.UnnamedConstraintParameter.api_package.Marker<U> { public static @string Name(T self) => self.Name(); }
    public readonly partial struct apiꓸNumΔshapeDyn<T, U> : apiꓸNumΔshape<T, U> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct apiꓸNumΔshapeOf<T, U> : apiꓸNumΔshape<T, U> where T : go.UnnamedConstraintParameter.api_package.Num<U> where U : /* ~int | ~string */ IAdditionOperators<U, U, U>, IEqualityOperators<U, U, bool>, IComparisonOperators<U, U, bool>, new() { public static @string Name(T self) => self.Name(); }
    public readonly partial struct fmtꓸStringerΔshapeDyn<T> : fmtꓸStringerΔshape<T> { static global::System.Func<T, @string> ᴛString; public static @string String(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛString, typeof(T), "String")(self); }
    public readonly partial struct fmtꓸStringerΔshapeOf<T> : fmtꓸStringerΔshape<T> where T : fmt_package.Stringer { public static @string String(T self) => self.String(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(over_package.Reg<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class overᴛReg;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class overᴛReg {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Reg<T, U, TΔFree>> Add<T, U, TΔFree>(this ж<Reg<T, U, TΔFree>> Ꮡr, T t) where TΔFree : struct, apiꓸFreeΔshape<T, U> => over_package.Add⁔<T, U, TΔFree>(Ꮡr, t);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string /*s*/ All<T, U, TΔFree>(this ref Reg<T, U, TΔFree> r) where TΔFree : struct, apiꓸFreeΔshape<T, U> => over_package.All⁔<T, U, TΔFree>(ref r);
}
// </MethodForwarders>
