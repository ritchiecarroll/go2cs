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
using static go.ForeignValueTypeConstraint.lib.hand_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b537472696e67282920737472696e673b207e696e74207c207e696e7436347d", "Number_S")]
[assembly: GoDynamicTypeLift("696e746572666163657b537472696e67282920737472696e677d", "Written_S")]
[assembly: GoInlineConstraintLift("Nil", 1, "Pointer_PT")]
[assembly: GoInlineConstraintLift("Number", 0, "Number_S")]
[assembly: GoInlineConstraintLift("Pointer", 1, "Pointer_PT")]
[assembly: GoInlineConstraintLift("Pointers", 1, "Pointers_PT")]
[assembly: GoInlineConstraintLift("Written", 0, "Written_S")]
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
[assembly: GoPositionMap("hand.go", "hand.cs", "AB0myKaoAAgG6JSCppTmkJTQpMAACAS4pqCUkNjukJSQAAcQwKbA")]
// </GoSourcePositionMaps>

namespace go.ForeignValueTypeConstraint.lib;

using static go.ForeignValueTypeConstraint.lib.hand_package;

[GoPackage("hand")]
public static partial class hand_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoLocalName("renamed", Stored = typeof(go.fmt_package.Stringer))] internal partial interface renamedᴅ {}
    public partial interface Number_S<ΔT> {}
    public partial interface Pointer_PT<T> {}
    public partial interface Pointers_PT<T> {}
    public partial interface Written_S {}
    public partial interface big {}
    public partial interface nested {}
    public partial interface stringish {}
    public partial interface wide {}
    [GoValueClone("V")] public partial struct Holder<S> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸForeignValueTypeConstraintꓸlib() => builtin.initPackage(typeof(go.ForeignValueTypeConstraint.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸForeignValueTypeConstraintꓸlibꓸnamed() => builtin.initPackage(typeof(go.ForeignValueTypeConstraint.lib.named_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface Number_SΔshape<T> { static abstract @string String(T self); }
    public interface Pointers_PTΔshape<TΔself, T> { static abstract @string String(TΔself self); }
    public interface stringishΔshape<T> { static abstract @string String(T self); }
    public readonly partial struct Number_SΔshapeDyn<T> : Number_SΔshape<T> { static global::System.Func<T, @string> ᴛString; public static @string String(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛString, typeof(T), "String")(self); }
    public readonly partial struct Number_SΔshapeOf<T> : Number_SΔshape<T> where T : Number_S<T> { public static @string String(T self) => self.String(); }
    public readonly partial struct Pointers_PTΔshapeDyn<TΔself, T> : Pointers_PTΔshape<TΔself, T> { static global::System.Func<TΔself, @string> ᴛString; public static @string String(TΔself self) => global::go.golib.GoShapeWitness.Bind(ref ᴛString, typeof(TΔself), "String")(self); }
    public readonly partial struct Pointers_PTΔshapeOf<TΔself, T> : Pointers_PTΔshape<TΔself, T> where TΔself : Pointers_PT<T> { public static @string String(TΔself self) => self.String(); }
    public readonly partial struct stringishΔshapeDyn<T> : stringishΔshape<T> { static global::System.Func<T, @string> ᴛString; public static @string String(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛString, typeof(T), "String")(self); }
    public readonly partial struct stringishΔshapeOf<T> : stringishΔshape<T> where T : stringish { public static @string String(T self) => self.String(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(hand_package.Holder<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class handᴛHolder;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class handᴛHolder {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string Name<S>(this Holder<S> h) => hand_package.Name⁔<S>(h);
}
// </MethodForwarders>
