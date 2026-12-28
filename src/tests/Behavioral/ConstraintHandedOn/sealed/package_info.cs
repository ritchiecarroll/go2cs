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
using static go.ConstraintHandedOn.sealed_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b436c6f73652829206572726f723b204e616d65282920737472696e677d", "in2_T")]
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e677d", "nm_T")]
[assembly: GoInlineConstraintLift("in", 0, "nm_T")]
[assembly: GoInlineConstraintLift("in2", 0, "in2_T")]
[assembly: GoInlineConstraintLift("nm", 0, "nm_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<S, Pub>(Pointer = true)]
[assembly: GoImplement<S, Pub>]
[assembly: GoImplement<S, Sealed>(Pointer = true)]
[assembly: GoImplement<S, Sealed>]
[assembly: GoImplement<S, in2_T>]
[assembly: GoImplement<S, named>]
[assembly: GoImplement<S, nm_T>]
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
[assembly: GoPositionMap("sealed.go", "sealed.cs", "ABUkgoKUkJLA4pDYkO7AopDSqA==")]
// </GoSourcePositionMaps>

namespace go.ConstraintHandedOn;

using static go.ConstraintHandedOn.sealed_package;

[GoPackage("sealed")]
public static partial class sealed_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface in2_T {}
    internal partial interface named {}
    internal partial interface nm_T {}
    public partial interface Pub {}
    public partial interface Sealed {}
    public partial interface Wide {}
    public partial interface closer {}
    public partial struct S {}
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
    internal interface in2_TΔshape<T> { static abstract error Close(T self); static abstract @string Name(T self); }
    internal interface namedΔshape<T> { static abstract @string Name(T self); }
    internal interface nm_TΔshape<T> { static abstract @string Name(T self); }
    internal readonly partial struct in2_TΔshapeOf<T> : in2_TΔshape<T> where T : in2_T { public static error Close(T self) => self.Close(); public static @string Name(T self) => self.Name(); }
    internal readonly partial struct in2_TΔshapeViaPub<T, W> : in2_TΔshape<T> where W : struct, PubΔshape<T> { public static error Close(T self) => W.Close(self); public static @string Name(T self) => W.Name(self); }
    internal readonly partial struct namedΔshapeOf<T> : namedΔshape<T> where T : named { public static @string Name(T self) => self.Name(); }
    internal readonly partial struct namedΔshapeViaPub<T, W> : namedΔshape<T> where W : struct, PubΔshape<T> { public static @string Name(T self) => W.Name(self); }
    internal readonly partial struct nm_TΔshapeOf<T> : nm_TΔshape<T> where T : nm_T { public static @string Name(T self) => self.Name(); }
    internal readonly partial struct nm_TΔshapeViaPub<T, W> : nm_TΔshape<T> where W : struct, PubΔshape<T> { public static @string Name(T self) => W.Name(self); }
    internal readonly partial struct nm_TΔshapeViaSealed<T, W> : nm_TΔshape<T> where W : struct, SealedΔshape<T> { public static @string Name(T self) => W.Name(self); }
    public interface PubΔshape<T> { static abstract error Close(T self); static abstract @string Name(T self); }
    public interface SealedΔshape<T> : closerΔshape<T> { static abstract @string Name(T self); }
    public interface closerΔshape<T> { static abstract error Close(T self); static abstract void seal(T self); }
    public readonly partial struct PubΔshapeDyn<T> : PubΔshape<T> { static global::System.Func<T, error> ᴛClose; public static error Close(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛClose, typeof(T), "Close")(self); static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct PubΔshapeOf<T> : PubΔshape<T> where T : Pub { public static error Close(T self) => self.Close(); public static @string Name(T self) => self.Name(); }
    public readonly partial struct SealedΔshapeDyn<T> : SealedΔshape<T> { public static error Close(T self) => global::go.golib.GoShapeWitness.As<T, Sealed>(self).Close(); public static @string Name(T self) => global::go.golib.GoShapeWitness.As<T, Sealed>(self).Name(); public static void seal(T self) => global::go.golib.GoShapeWitness.As<T, Sealed>(self).seal(); }
    public readonly partial struct SealedΔshapeOf<T> : SealedΔshape<T> where T : Sealed { public static error Close(T self) => self.Close(); public static @string Name(T self) => self.Name(); public static void seal(T self) => self.seal(); }
    public readonly partial struct closerΔshapeOf<T> : closerΔshape<T> where T : closer { public static error Close(T self) => self.Close(); public static void seal(T self) => self.seal(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(sealed_package.S)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sealedᴛS;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class sealedᴛS {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Close(this S _) => sealed_package.Close⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void seal(this S _) => sealed_package.seal⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this S s) => sealed_package.Name⁔(s);
}
// </MethodForwarders>
