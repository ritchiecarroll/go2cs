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
using api = go.WitnessTypeOwnConstraint.api_package;
// </ImportedTypeAliases>

using go;
using static go.WitnessTypeOwnConstraint.rotate_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b48616e646c6528737472696e6729206572726f723b204f757470757428696e74297d", "Rotating_H")]
[assembly: GoDynamicTypeLift("696e746572666163657b5769746e657373547970654f776e436f6e73747261696e742f6170692e48616e646c65723b205769746e657373547970654f776e436f6e73747261696e742f6170692e4f75747075747465727d", "Rotating_H")]
[assembly: GoInlineConstraintLift("NewRotating", 0, "NewRotating_H")]
[assembly: GoInlineConstraintLift("Rotating", 0, "Rotating_H")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<Rotating<go.WitnessTypeOwnConstraint.api_package.HandlerOutputter, Rotating_HΔshapeDyn<go.WitnessTypeOwnConstraint.api_package.HandlerOutputter>>, go.WitnessTypeOwnConstraint.api_package.Handler>(Pointer = true)]
[assembly: GoImplement<go.WitnessTypeOwnConstraint.api_package.HandlerOutputter, NewRotating_H>]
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
[assembly: GoPositionMap("rotate.go", "rotate.cs", "ABoeuIKCppCUoICkkLiCgpSCppSCpg==", "33-47:1")]
// </GoSourcePositionMaps>

namespace go.WitnessTypeOwnConstraint;

using static go.WitnessTypeOwnConstraint.rotate_package;
using api = go.WitnessTypeOwnConstraint.api_package;

[GoPackage("rotate")]
public static partial class rotate_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface NewRotating_H {}
    public partial interface Rotating_H {}
    [GoTypeArgs("H")] [GoValueClone("handler")] public partial struct Rotating<H, HΔRotating_H> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸWitnessTypeOwnConstraintꓸapi() => builtin.initPackage(typeof(go.WitnessTypeOwnConstraint.api_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface NewRotating_HΔshape<T> { static abstract error Handle(T self, @string s); static abstract void Output(T self, nint n); }
    public interface Rotating_HΔshape<T> { static abstract error Handle(T self, @string s); static abstract void Output(T self, nint n); }
    public readonly partial struct NewRotating_HΔshapeDyn<T> : NewRotating_HΔshape<T> { static global::System.Func<T, @string, error> ᴛHandle; public static error Handle(T self, @string s) => global::go.golib.GoShapeWitness.Bind(ref ᴛHandle, typeof(T), "Handle")(self, s); static global::System.Action<T, nint> ᴛOutput; public static void Output(T self, nint n) => global::go.golib.GoShapeWitness.Bind(ref ᴛOutput, typeof(T), "Output")(self, n); }
    public readonly partial struct NewRotating_HΔshapeOf<T> : NewRotating_HΔshape<T> where T : NewRotating_H { public static error Handle(T self, @string s) => self.Handle(s); public static void Output(T self, nint n) => self.Output(n); }
    public readonly partial struct Rotating_HΔshapeDyn<T> : Rotating_HΔshape<T> { static global::System.Func<T, @string, error> ᴛHandle; public static error Handle(T self, @string s) => global::go.golib.GoShapeWitness.Bind(ref ᴛHandle, typeof(T), "Handle")(self, s); static global::System.Action<T, nint> ᴛOutput; public static void Output(T self, nint n) => global::go.golib.GoShapeWitness.Bind(ref ᴛOutput, typeof(T), "Output")(self, n); }
    public readonly partial struct Rotating_HΔshapeOf<T> : Rotating_HΔshape<T> where T : Rotating_H { public static error Handle(T self, @string s) => self.Handle(s); public static void Output(T self, nint n) => self.Output(n); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(rotate_package.Rotating<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class rotateᴛRotating;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class rotateᴛRotating {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Handle<H, HΔRotating_H>(this ref Rotating<H, HΔRotating_H> r, @string s) where HΔRotating_H : struct, Rotating_HΔshape<H> => rotate_package.Handle⁔<H, HΔRotating_H>(ref r, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void reopen<H, HΔRotating_H>(this ref Rotating<H, HΔRotating_H> r) where HΔRotating_H : struct, Rotating_HΔshape<H> => rotate_package.reopen⁔<H, HΔRotating_H>(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static H Inner<H, HΔRotating_H>(this ref Rotating<H, HΔRotating_H> r) where HΔRotating_H : struct, Rotating_HΔshape<H> => rotate_package.Inner⁔<H, HΔRotating_H>(ref r);
}
// </MethodForwarders>
