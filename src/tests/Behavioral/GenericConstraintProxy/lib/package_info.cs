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
using static go.GenericConstraintProxy.lib_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b4c656e282920696e747d", "Inner_T")]
[assembly: GoInlineConstraintLift("Inner", 0, "Inner_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<Base, Marked>(Pointer = true)]
[assembly: GoImplement<Tally, Marked>(Pointer = true)]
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
[assembly: GoPositionMap("assert.go", "assert.cs", "yKKClA==")]
[assembly: GoPositionMap("holder.go", "holder.cs", "AAoMkJTAgKKQksD6+sA=")]
[assembly: GoPositionMap("lib.go", "lib.cs", "AAgMkNiQ1JAAChaAgKIABhCUwICkwKLAgKbCgoKmooIABxLSgoKClA==")]
// </GoSourcePositionMaps>

namespace go.GenericConstraintProxy;

using static go.GenericConstraintProxy.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Inner_T {}
    public partial interface Lener {}
    public partial interface Marked {}
    public partial interface Mover<T> {}
    public partial interface Ordered<T> {}
    public partial interface Sealed<T> {}
    public partial struct Base {}
    [GoTypeArgs("E", "S")] [GoValueClone("ΔS")] public partial struct Deck<E, S, SΔSealed> {}
    [GoTypeArgs("T")] [GoValueClone("V")] public partial struct Holder<T, TΔMarked> {}
    public partial struct Tally {}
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
    public interface LenerΔshape<T> { static abstract nint Len(T self); }
    public interface MarkedΔshape<T> { static abstract nint Open(T self); static abstract void mark(T self, @string note); }
    public interface OrderedΔshape<TΔself, T> { static abstract bool Before(TΔself self, T p0); static abstract void mark(TΔself self, @string note); }
    public interface SealedΔshape<TΔself, T> { static abstract T Open(TΔself self); static abstract T seal(TΔself self, T p0); }
    public readonly partial struct LenerΔshapeDyn<T> : LenerΔshape<T> { static global::System.Func<T, nint> ᴛLen; public static nint Len(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛLen, typeof(T), "Len")(self); }
    public readonly partial struct LenerΔshapeOf<T> : LenerΔshape<T> where T : Lener { public static nint Len(T self) => self.Len(); }
    public readonly partial struct MarkedΔshapeDyn<T> : MarkedΔshape<T> { public static nint Open(T self) => global::go.golib.GoShapeWitness.As<T, Marked>(self).Open(); public static void mark(T self, @string note) => global::go.golib.GoShapeWitness.As<T, Marked>(self).mark(note); }
    public readonly partial struct MarkedΔshapeOf<T> : MarkedΔshape<T> where T : Marked { public static nint Open(T self) => self.Open(); public static void mark(T self, @string note) => self.mark(note); }
    public readonly partial struct OrderedΔshapeDyn<TΔself, T> : OrderedΔshape<TΔself, T> { public static bool Before(TΔself self, T p0) => global::go.golib.GoShapeWitness.As<TΔself, Ordered<T>>(self).Before(p0); public static void mark(TΔself self, @string note) => global::go.golib.GoShapeWitness.As<TΔself, Ordered<T>>(self).mark(note); }
    public readonly partial struct OrderedΔshapeOf<TΔself, T> : OrderedΔshape<TΔself, T> where TΔself : Ordered<T> { public static bool Before(TΔself self, T p0) => self.Before(p0); public static void mark(TΔself self, @string note) => self.mark(note); }
    public readonly partial struct SealedΔshapeDyn<TΔself, T> : SealedΔshape<TΔself, T> { public static T Open(TΔself self) => global::go.golib.GoShapeWitness.As<TΔself, Sealed<T>>(self).Open(); public static T seal(TΔself self, T p0) => global::go.golib.GoShapeWitness.As<TΔself, Sealed<T>>(self).seal(p0); }
    public readonly partial struct SealedΔshapeOf<TΔself, T> : SealedΔshape<TΔself, T> where TΔself : Sealed<T> { public static T Open(TΔself self) => self.Open(); public static T seal(TΔself self, T p0) => self.seal(p0); }
    public readonly partial struct TallyжMarkedΔshape : MarkedΔshape<ж<Tally>> { public static nint Open(ж<Tally> self) => self.Open(); public static void mark(ж<Tally> self, @string note) => self.mark(note); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Base)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛBase;
[GoMethodHost(typeof(lib_package.Deck<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛDeck;
[GoMethodHost(typeof(lib_package.Holder<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛHolder;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛBase {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint seal(this ref Base b, nint v) => lib_package.seal⁔(ref b, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Open(this ref Base b) => lib_package.Open⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void mark(this ref Base b, @string note) => lib_package.mark⁔(ref b, note);
}
partial class libᴛDeck {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (E, E) Seal<E, S, SΔSealed>(this Deck<E, S, SΔSealed> d, E v) where SΔSealed : struct, SealedΔshape<S, E> => lib_package.Seal⁔<E, S, SΔSealed>(d, v);
}
partial class libᴛHolder {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static nint Bump<T, TΔMarked>(this Holder<T, TΔMarked> h) where TΔMarked : struct, MarkedΔshape<T> => lib_package.Bump⁔<T, TΔMarked>(h);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Twice<T, TΔMarked>(this ж<Holder<T, TΔMarked>> Ꮡh) where TΔMarked : struct, MarkedΔshape<T> => lib_package.Twice⁔<T, TΔMarked>(Ꮡh);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Action<@string> Mark<T, TΔMarked>(this Holder<T, TΔMarked> h) where TΔMarked : struct, MarkedΔshape<T> => lib_package.Mark⁔<T, TΔMarked>(h);
}
// </MethodForwarders>
