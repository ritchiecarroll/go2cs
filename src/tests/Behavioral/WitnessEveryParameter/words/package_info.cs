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
using static go.WitnessEveryParameter.words_package;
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
[assembly: GoInlineConstraintLift("mix", 1, "mix_W")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<P64, Value2>(Pointer = true)]
[assembly: GoImplement<P64, Value>(Pointer = true)]
[assembly: GoImplement<P64, Word>(Pointer = true)]
[assembly: GoImplement<P64, mix_W<ж<P64>>>(Closed = true, ConstraintProxy = true)]
[assembly: GoImplement<W64, Value2>(Pointer = true)]
[assembly: GoImplement<W64, Value2>]
[assembly: GoImplement<W64, Value>(Pointer = true)]
[assembly: GoImplement<W64, Word>(Pointer = true)]
[assembly: GoImplement<W64, mix_W<W64>>]
[assembly: GoImplement<two, Value2>]
[assembly: GoImplement<two, mix_W<Value2>>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(P64))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("words.go", "words.cs", "ABsogoLYgoKUsoIACAb4gpSogsIACQyCgg==")]
// </GoSourcePositionMaps>

namespace go.WitnessEveryParameter;

using static go.WitnessEveryParameter.words_package;

[GoPackage("words")]
public static partial class words_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface mix_W<T> {}
    internal partial struct two {}
    public partial interface Value {}
    public partial interface Value2 {}
    public partial interface Word {}
    public partial interface wrap<T> {}
    public partial struct P64 {}
    public partial struct W64 {}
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
    public interface ValueΔshape<T> { static abstract @string Kind(T self); }
    public interface WordΔshape<T> : ValueΔshape<T> { static abstract nint Bits(T self); }
    public interface wrapΔshape<TΔself, T> : ValueΔshape<TΔself> { static abstract T Wrap(TΔself self, nint n); }
    public readonly partial struct P64жWordΔshape : WordΔshape<ж<P64>> { public static nint Bits(ж<P64> self) => self.Bits(); public static @string Kind(ж<P64> self) => self.Kind(); }
    public readonly partial struct P64жwrapΔshape : wrapΔshape<ж<P64>, ж<P64>> { public static @string Kind(ж<P64> self) => self.Kind(); public static ж<P64> Wrap(ж<P64> self, nint n) => self.Wrap(n); }
    public readonly partial struct ValueΔshapeOf<T> : ValueΔshape<T> where T : Value { public static @string Kind(T self) => self.Kind(); }
    public readonly partial struct WordΔshapeDyn<T> : WordΔshape<T> { static global::System.Func<T, nint> ᴛBits; public static nint Bits(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛBits, typeof(T), "Bits")(self); static global::System.Func<T, @string> ᴛKind; public static @string Kind(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛKind, typeof(T), "Kind")(self); }
    public readonly partial struct WordΔshapeOf<T> : WordΔshape<T> where T : Word { public static nint Bits(T self) => self.Bits(); public static @string Kind(T self) => self.Kind(); }
    public readonly partial struct wrapΔshapeDyn<TΔself, T> : wrapΔshape<TΔself, T> { static global::System.Func<TΔself, @string> ᴛKind; public static @string Kind(TΔself self) => global::go.golib.GoShapeWitness.Bind(ref ᴛKind, typeof(TΔself), "Kind")(self); static global::System.Func<TΔself, nint, T> ᴛWrap; public static T Wrap(TΔself self, nint n) => global::go.golib.GoShapeWitness.Bind(ref ᴛWrap, typeof(TΔself), "Wrap")(self, n); }
    public readonly partial struct wrapΔshapeOf<TΔself, T> : wrapΔshape<TΔself, T> where TΔself : wrap<T> { public static @string Kind(TΔself self) => self.Kind(); public static T Wrap(TΔself self, nint n) => self.Wrap(n); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(words_package.P64)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class wordsᴛP64;
[GoMethodHost(typeof(words_package.W64)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class wordsᴛW64;
[GoMethodHost(typeof(words_package.two)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class wordsᴛtwo;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class wordsᴛP64 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Kind(this ref P64 _) => words_package.Kind⁔(ref _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Bits(this ref P64 w) => words_package.Bits⁔(ref w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<P64> Wrap(this ref P64 _, nint n) => words_package.Wrap⁔(ref _, n);
}
partial class wordsᴛW64 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Kind(this W64 _) => words_package.Kind⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Bits(this W64 w) => words_package.Bits⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static W64 Wrap(this W64 _, nint n) => words_package.Wrap⁔(_, n);
}
partial class wordsᴛtwo {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Kind(this two _) => words_package.Kind⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Bits(this two _) => words_package.Bits⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Value2 Wrap(this two _, nint n) => words_package.Wrap⁔(_, n);
}
// </MethodForwarders>
