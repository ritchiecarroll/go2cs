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
using low = go.WitnessEveryParameter.across.low_package;
// </ImportedTypeAliases>

using go;
using static go.WitnessEveryParameter.across.lib_package;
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
[assembly: GoInlineConstraintLift("Count", 1, "Count_PT")]
[assembly: GoInlineConstraintLift("Last", 1, "Count_PT")]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "AA0K6IKUprKCgpQACgqwkuCAgKKwgsKCAAkIuJKClA==")]
// </GoSourcePositionMaps>

namespace go.WitnessEveryParameter.across;

using static go.WitnessEveryParameter.across.lib_package;
using low = go.WitnessEveryParameter.across.low_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Count_PT<T, PT> {}
    public partial interface Last_type<T, PT> {}
    [GoTypeArgs("T", "*T")] public partial struct Stack<T, PTΔLinked, PTΔCount_PT> {}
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
    public interface Count_PTΔshape<TΔself, T, PT> { static abstract PT Next(TΔself self); }
    public interface lowꓸLinkedΔshape<TΔself, T, PT> { static abstract PT Link(TΔself self, PT p0); static abstract PT Next(TΔself self); }
    public readonly partial struct Count_PTΔshapeDyn<TΔself, T, PT> : Count_PTΔshape<TΔself, T, PT> { static global::System.Func<TΔself, PT> ᴛNext; public static PT Next(TΔself self) => global::go.golib.GoShapeWitness.Bind(ref ᴛNext, typeof(TΔself), "Next")(self); }
    public readonly partial struct lowꓸLinkedΔshapeDyn<TΔself, T, PT> : lowꓸLinkedΔshape<TΔself, T, PT> { static global::System.Func<TΔself, PT, PT> ᴛLink; public static PT Link(TΔself self, PT p0) => global::go.golib.GoShapeWitness.Bind(ref ᴛLink, typeof(TΔself), "Link")(self, p0); static global::System.Func<TΔself, PT> ᴛNext; public static PT Next(TΔself self) => global::go.golib.GoShapeWitness.Bind(ref ᴛNext, typeof(TΔself), "Next")(self); }
    public readonly partial struct lowꓸLinkedΔshapeOf<TΔself, T, PT> : lowꓸLinkedΔshape<TΔself, T, PT> where TΔself : go.WitnessEveryParameter.across.low_package.Linked<T, PT> { public static PT Link(TΔself self, PT p0) => self.Link(p0); public static PT Next(TΔself self) => self.Next(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Stack<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛStack;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛStack {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Push<T, PTΔLinked, PTΔCount_PT>(this ref Stack<T, PTΔLinked, PTΔCount_PT> s, ж<T> Ꮡp) /* where PT : low.Linked[T, *T] (erased: PT renders as ж<T>) */ where PTΔLinked : struct, lowꓸLinkedΔshape<ж<T>, T, ж<T>> where PTΔCount_PT : struct, Count_PTΔshape<ж<T>, T, ж<T>> => lib_package.Push⁔<T, PTΔLinked, PTΔCount_PT>(ref s, Ꮡp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static ж<T> /*p*/ Pop<T, PTΔLinked, PTΔCount_PT>(this ref Stack<T, PTΔLinked, PTΔCount_PT> s) /* where PT : low.Linked[T, *T] (erased: PT renders as ж<T>) */ where PTΔLinked : struct, lowꓸLinkedΔshape<ж<T>, T, ж<T>> where PTΔCount_PT : struct, Count_PTΔshape<ж<T>, T, ж<T>> => lib_package.Pop⁔<T, PTΔLinked, PTΔCount_PT>(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Len<T, PTΔLinked, PTΔCount_PT>(this Stack<T, PTΔLinked, PTΔCount_PT> s) /* where PT : low.Linked[T, *T] (erased: PT renders as ж<T>) */ where PTΔLinked : struct, lowꓸLinkedΔshape<ж<T>, T, ж<T>> where PTΔCount_PT : struct, Count_PTΔshape<ж<T>, T, ж<T>> => lib_package.Len⁔<T, PTΔLinked, PTΔCount_PT>(s);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Walk<T, PTΔLinked, PTΔCount_PT>(this Stack<T, PTΔLinked, PTΔCount_PT> s, Action<ж<T>> f) /* where PT : low.Linked[T, *T] (erased: PT renders as ж<T>) */ where PTΔLinked : struct, lowꓸLinkedΔshape<ж<T>, T, ж<T>> where PTΔCount_PT : struct, Count_PTΔshape<ж<T>, T, ж<T>> => lib_package.Walk⁔<T, PTΔLinked, PTΔCount_PT>(s, f);
}
// </MethodForwarders>
