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
using static go.main_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b537472696e67282920737472696e677d", "ext_U")]
[assembly: GoInlineConstraintLift("ext", 0, "ext_U")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<go.WitnessTypeOwnConstraint.api_package.HandlerOutputter, go.WitnessTypeOwnConstraint.rotate_package.Rotating_H>]
[assembly: GoImplement<go.WitnessTypeOwnConstraint.api_package.Text, both>(Pointer = true)]
[assembly: GoImplement<ptag, go.WitnessTypeOwnConstraint.lib_package.Both>(Pointer = true)]
[assembly: GoImplement<tag, go.WitnessTypeOwnConstraint.lib_package.Both>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.WitnessTypeOwnConstraint.api_package.Text))]
[assembly: GoFieldAccess(typeof(go.WitnessTypeOwnConstraint.lib_package.pile<,>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("forwards.go", "forwards.cs", "AAoQgICigAAPGKCUsAANGKCUsAAOGoKUoJTCggAKDtSQlJCU0oKmgoKCgoKCgg==")]
[assembly: GoPositionMap("inplace.go", "inplace.cs", "AA8ggoKCgoKUgpSClIKUgpSAkoKC", "35-35:1", "", "", "", "35:43,36:9")]
[assembly: GoPositionMap("main.go", "main.cs", "AAwWgtiClAAIAoKCgpSCgpSCgpSCgpSCgoKmgpSkpKSkvJCUhIKClIKCgpSClIKCgoKClIKCgoKUgg==")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;

[GoPackage("main")]
[GoTestMatchingConsoleOutput]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface both {}
    internal partial interface ext_U {}
    internal partial interface stringish {}
    internal partial struct note {}
    internal partial struct ptag {}
    internal partial struct tag {}
    public partial interface Conv<A, T> {}
    public partial interface ConvPlus<T> {}
    public partial interface KV<K, V, T> {}
    public partial interface Labeled<T, L> {}
    public partial interface Setter<T> {}
    public partial interface VK<V, K, T> {}
    public partial struct Ref {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸWitnessTypeOwnConstraintꓸapi() => builtin.initPackage(typeof(WitnessTypeOwnConstraint.api_package));
    [GoInit] internal static void initᴛᴛimportꓸWitnessTypeOwnConstraintꓸlib() => builtin.initPackage(typeof(WitnessTypeOwnConstraint.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸWitnessTypeOwnConstraintꓸrotate() => builtin.initPackage(typeof(WitnessTypeOwnConstraint.rotate_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface ext_UΔshape<T> { static abstract @string String(T self); }
    internal interface stringishΔshape<T> { static abstract @string String(T self); }
    internal readonly partial struct ext_UΔshapeOf<T> : ext_UΔshape<T> where T : ext_U { public static @string String(T self) => self.String(); }
    internal readonly partial struct ext_UΔshapeViastringish<T, W> : ext_UΔshape<T> where W : struct, stringishΔshape<T> { public static @string String(T self) => W.String(self); }
    internal readonly partial struct noteжfmtꓸStringerΔshape : fmtꓸStringerΔshape<ж<note>> { public static @string String(ж<note> self) => self.String(); }
    internal readonly partial struct noteжstringishΔshape : stringishΔshape<ж<note>> { public static @string String(ж<note> self) => self.String(); }
    internal readonly partial struct stringishΔshapeOf<T> : stringishΔshape<T> where T : stringish { public static @string String(T self) => self.String(); }
    public interface ConvPlusΔshape<TΔself, T> { static abstract @string Conv(TΔself self, @string p0); }
    public interface ConvΔshape<TΔself, A, T> { static abstract A Conv(TΔself self, A p0); }
    public interface KVΔshape<TΔself, K, V, T> { static abstract void Put(TΔself self, K p0, V p1); }
    public interface LabeledΔshape<TΔself, T, L> { static abstract L Label(TΔself self); static abstract void Set(TΔself self, @string p0); }
    public interface SetterΔshape<TΔself, T> { static abstract void Set(TΔself self, @string p0); }
    public interface VKΔshape<TΔself, V, K, T> { static abstract void Put(TΔself self, K p0, V p1); }
    public interface fmtꓸStringerΔshape<T> { static abstract @string String(T self); }
    public readonly partial struct ConvPlusΔshapeOf<TΔself, T> : ConvPlusΔshape<TΔself, T> where TΔself : ConvPlus<T> { public static @string Conv(TΔself self, @string p0) => self.Conv(p0); }
    public readonly partial struct ConvΔshapeOf<TΔself, A, T> : ConvΔshape<TΔself, A, T> where TΔself : Conv<A, T> { public static A Conv(TΔself self, A p0) => self.Conv(p0); }
    public readonly partial struct KVΔshapeOf<TΔself, K, V, T> : KVΔshape<TΔself, K, V, T> where TΔself : KV<K, V, T> { public static void Put(TΔself self, K p0, V p1) => self.Put(p0, p1); }
    public readonly partial struct LabeledΔshapeOf<TΔself, T, L> : LabeledΔshape<TΔself, T, L> where TΔself : Labeled<T, L> { public static L Label(TΔself self) => self.Label(); public static void Set(TΔself self, @string p0) => self.Set(p0); }
    public readonly partial struct RefжConvPlusΔshape : ConvPlusΔshape<ж<Ref>, Ref> { public static @string Conv(ж<Ref> self, @string p0) => self.Conv(p0); }
    public readonly partial struct RefжConvΔshape : ConvΔshape<ж<Ref>, @string, Ref> { public static @string Conv(ж<Ref> self, @string p0) => self.Conv(p0); }
    public readonly partial struct RefжKVΔshape : KVΔshape<ж<Ref>, nint, nint, Ref> { public static void Put(ж<Ref> self, nint p0, nint p1) => self.Put(p0, p1); }
    public readonly partial struct RefжLabeledΔshape : LabeledΔshape<ж<Ref>, Ref, @string> { public static @string Label(ж<Ref> self) => self.Label(); public static void Set(ж<Ref> self, @string p0) => self.Set(p0); }
    public readonly partial struct RefжSetterΔshape : SetterΔshape<ж<Ref>, Ref> { public static void Set(ж<Ref> self, @string p0) => self.Set(p0); }
    public readonly partial struct RefжVKΔshape : VKΔshape<ж<Ref>, nint, nint, Ref> { public static void Put(ж<Ref> self, nint p0, nint p1) => self.Put(p0, p1); }
    public readonly partial struct SetterΔshapeOf<TΔself, T> : SetterΔshape<TΔself, T> where TΔself : Setter<T> { public static void Set(TΔself self, @string p0) => self.Set(p0); }
    public readonly partial struct VKΔshapeOf<TΔself, V, K, T> : VKΔshape<TΔself, V, K, T> where TΔself : VK<V, K, T> { public static void Put(TΔself self, K p0, V p1) => self.Put(p0, p1); }
    public readonly partial struct fmtꓸStringerΔshapeOf<T> : fmtꓸStringerΔshape<T> where T : fmt_package.Stringer { public static @string String(T self) => self.String(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.Ref)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛRef;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛRef {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Conv(this ref Ref r, @string s) => main_package.Conv⁔(ref r, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Put(this ref Ref r, nint k, nint v) => main_package.Put⁔(ref r, k, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Set(this ref Ref r, @string s) => main_package.Set⁔(ref r, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Label(this ref Ref r) => main_package.Label⁔(ref r);
}
// </MethodForwarders>
