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
[assembly: GoDynamicTypeLift("7374727563747b50726f6d6f746564496e7465726661636544657074682f6c69622e577261703b2050726f6d6f746564496e7465726661636544657074682e64656570337d", "Two_Out")]
[assembly: GoInlineConstraintLift("all", 1, "all_P")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(GA<>), typeof(go.PromotedInterfaceDepth.lib_package.Speaker))]
[assembly: GoImplement(typeof(GP<>), typeof(go.PromotedInterfaceDepth.lib_package.Speaker))]
[assembly: GoImplement(typeof(Gen<>), typeof(go.PromotedInterfaceDepth.lib_package.Speaker))]
[assembly: GoImplement(typeof(Gen<>), typeof(go.PromotedInterfaceDepth.lib_package.Speaker), Promoted = true)]
[assembly: GoImplement<A, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<Beside, go.PromotedInterfaceDepth.lib_package.Speaker>(Pointer = true)]
[assembly: GoImplement<Beside, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<DA, go.PromotedInterfaceDepth.lib_package.Speaker>(Pointer = true)]
[assembly: GoImplement<DA, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<DM, go.PromotedInterfaceDepth.lib_package.Speaker>(Pointer = true)]
[assembly: GoImplement<DM, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<F, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<FF, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<FT, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<G, go.PromotedInterfaceDepth.lib_package.Speaker>(Promoted = true)]
[assembly: GoImplement<G, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<GA<@string>, go.PromotedInterfaceDepth.lib_package.Speaker>(Pointer = true)]
[assembly: GoImplement<GA<@string>, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<GF, go.PromotedInterfaceDepth.lib_package.Speaker>(Promoted = true)]
[assembly: GoImplement<GF, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<GP<nint>, go.PromotedInterfaceDepth.lib_package.Speaker>(Pointer = true)]
[assembly: GoImplement<GP<nint>, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<GT, go.PromotedInterfaceDepth.lib_package.Two>(Promoted = true)]
[assembly: GoImplement<GT, go.PromotedInterfaceDepth.lib_package.Two>]
[assembly: GoImplement<Gen<nint>, go.PromotedInterfaceDepth.lib_package.Speaker>(Pointer = true)]
[assembly: GoImplement<Gen<nint>, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<H, go.PromotedInterfaceDepth.lib_package.Speaker>(Promoted = true)]
[assembly: GoImplement<H, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<HP, go.PromotedInterfaceDepth.lib_package.Speaker>(Promoted = true)]
[assembly: GoImplement<HP, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<In, go.PromotedInterfaceDepth.lib_package.Speaker>(Pointer = true)]
[assembly: GoImplement<In, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<InG, go.PromotedInterfaceDepth.lib_package.Speaker>(Pointer = true)]
[assembly: GoImplement<InG, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<InM, go.PromotedInterfaceDepth.lib_package.Speaker>(Pointer = true)]
[assembly: GoImplement<InM, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<InP, go.PromotedInterfaceDepth.lib_package.Speaker>(Pointer = true)]
[assembly: GoImplement<InP, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<L, go.PromotedInterfaceDepth.lib_package.Speaker>(Promoted = true)]
[assembly: GoImplement<L, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<LO, go.PromotedInterfaceDepth.lib_package.Speaker>(Promoted = true)]
[assembly: GoImplement<LO, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<OO, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<P, go.PromotedInterfaceDepth.lib_package.Speaker>(Promoted = true)]
[assembly: GoImplement<P, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<T, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<T, go.PromotedInterfaceDepth.lib_package.Two>(ConstraintProxy = true)]
[assembly: GoImplement<T, go.PromotedInterfaceDepth.lib_package.Two>(Promoted = true)]
[assembly: GoImplement<Two, go.PromotedInterfaceDepth.lib_package.Speaker>(Pointer = true)]
[assembly: GoImplement<Two, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<TwoForeign, go.PromotedInterfaceDepth.lib_package.Speaker>(Pointer = true)]
[assembly: GoImplement<TwoForeign, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<Two_Out, go.PromotedInterfaceDepth.lib_package.Speaker>(Pointer = true)]
[assembly: GoImplement<Two_Out, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<deep0, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<deep1, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<deep2, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<deep3, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<go.PromotedInterfaceDepth.lib_package.Say, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<go.PromotedInterfaceDepth.mid_package.A, go.PromotedInterfaceDepth.lib_package.Speaker>(Pointer = true)]
[assembly: GoImplement<go.PromotedInterfaceDepth.mid_package.A, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<go.PromotedInterfaceDepth.mid_package.B, go.PromotedInterfaceDepth.lib_package.Speaker>(Pointer = true)]
[assembly: GoImplement<go.PromotedInterfaceDepth.mid_package.B, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<main_local, go.PromotedInterfaceDepth.lib_package.Speaker>(Pointer = true)]
[assembly: GoImplement<main_local, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<over, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<said, go.PromotedInterfaceDepth.lib_package.Speaker>]
[assembly: GoImplement<saidByPointer, go.PromotedInterfaceDepth.lib_package.Speaker>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Two))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("defined.go", "defined.cs", "ADc4AAkQwKSCgoKC0vLSgoKSkoKCgoI=")]
[assembly: GoPositionMap("main.go", "main.cs", "AAwcAGhWkAAIBNiCgoIADgaCgoKC8vLSgrKClIKCgoqCgoIABxLulIKygoI=")]
// </GoSourcePositionMaps>

namespace go;

using go.PromotedInterfaceDepth;

[GoTestMatchingConsoleOutput]
[GoPackage("main")]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface all_P<T> {}
    internal partial struct deep0 {}
    internal partial struct deep1 {}
    internal partial struct deep2 {}
    internal partial struct deep3 {}
    [GoLocalName("local", Number = 1)] internal partial struct main_local {}
    internal partial struct over {}
    internal partial struct said {}
    internal partial struct saidByPointer {}
    public partial struct A {}
    public partial struct Beside {}
    public partial struct DA {}
    public partial struct DM {}
    public partial struct F {}
    public partial struct FF {}
    public partial struct FT {}
    public partial struct G {}
    [GoValueClone("t")] public partial struct GA<T> {}
    public partial struct GF {}
    public partial struct GP<T> {}
    public partial struct GT {}
    [GoValueClone("x")] public partial struct Gen<X> {}
    public partial struct H {}
    public partial struct HP {}
    public partial struct In {}
    public partial struct InG {}
    public partial struct InM {}
    public partial struct InP {}
    public partial struct L {}
    public partial struct LO {}
    public partial struct OO {}
    public partial struct P {}
    public partial struct T {}
    [GoBoxViews] public partial struct Two {}
    public partial struct TwoForeign {}
    public partial struct Two_Out {}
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
    internal interface all_PΔshape<TΔself, T> : libꓸSpeakerΔshape<TΔself> {  }
    internal readonly partial struct Besideжall_PΔshape : all_PΔshape<ж<Beside>, Beside> { public static @string Speak(ж<Beside> self) => self.Speak(); }
    internal readonly partial struct DAжall_PΔshape : all_PΔshape<ж<DA>, DA> { public static @string Speak(ж<DA> self) => self.Value.Wrap.Speaker.Speak(); }
    internal readonly partial struct DMжall_PΔshape : all_PΔshape<ж<DM>, DM> { public static @string Speak(ж<DM> self) => self.Value.Wrap.Speaker.Speak(); }
    internal readonly partial struct Fжall_PΔshape : all_PΔshape<ж<F>, F> { public static @string Speak(ж<F> self) => self.Value.Speaker.Speak(); }
    internal readonly partial struct GAжall_PΔshape<T> : all_PΔshape<ж<GA<T>>, GA<T>> { public static @string Speak(ж<GA<T>> self) => self.Value.Wrap.Speaker.Speak(); }
    internal readonly partial struct GFжall_PΔshape : all_PΔshape<ж<GF>, GF> { public static @string Speak(ж<GF> self) => self.Value.FF.Speaker.Speak(); }
    internal readonly partial struct GPжall_PΔshape<T> : all_PΔshape<ж<GP<T>>, GP<T>> { public static @string Speak(ж<GP<T>> self) => self.Value.Wrap.Value.Speaker.Speak(); }
    internal readonly partial struct GTжall_PΔshape : all_PΔshape<ж<GT>, GT> { public static @string Speak(ж<GT> self) => self.Value.FT.Two.Speak(); }
    internal readonly partial struct Genжall_PΔshape<X> : all_PΔshape<ж<Gen<X>>, Gen<X>> { public static @string Speak(ж<Gen<X>> self) => self.Value.F.Speaker.Speak(); }
    internal readonly partial struct Gжall_PΔshape : all_PΔshape<ж<G>, G> { public static @string Speak(ж<G> self) => self.Value.F.Speaker.Speak(); }
    internal readonly partial struct HPжall_PΔshape : all_PΔshape<ж<HP>, HP> { public static @string Speak(ж<HP> self) => self.Value.G.Value.F.Speaker.Speak(); }
    internal readonly partial struct Hжall_PΔshape : all_PΔshape<ж<H>, H> { public static @string Speak(ж<H> self) => self.Value.G.F.Speaker.Speak(); }
    internal readonly partial struct InGжall_PΔshape : all_PΔshape<ж<InG>, InG> { public static @string Speak(ж<InG> self) => self.Value.GA.Wrap.Speaker.Speak(); }
    internal readonly partial struct InMжall_PΔshape : all_PΔshape<ж<InM>, InM> { public static @string Speak(ж<InM> self) => self.Value.A.Wrap.Speaker.Speak(); }
    internal readonly partial struct InPжall_PΔshape : all_PΔshape<ж<InP>, InP> { public static @string Speak(ж<InP> self) => self.Value.A.Value.Wrap.Speaker.Speak(); }
    internal readonly partial struct Inжall_PΔshape : all_PΔshape<ж<In>, In> { public static @string Speak(ж<In> self) => self.Value.A.Wrap.Speaker.Speak(); }
    internal readonly partial struct LOжall_PΔshape : all_PΔshape<ж<LO>, LO> { public static @string Speak(ж<LO> self) => self.Value.OverDef.Def.Speaker.Speak(); }
    internal readonly partial struct Lжall_PΔshape : all_PΔshape<ж<L>, L> { public static @string Speak(ж<L> self) => self.Value.Def.Speaker.Speak(); }
    internal readonly partial struct OOжall_PΔshape : all_PΔshape<ж<OO>, OO> { public static @string Speak(ж<OO> self) => self.Speak(); }
    internal readonly partial struct Pжall_PΔshape : all_PΔshape<ж<P>, P> { public static @string Speak(ж<P> self) => self.Value.F.Value.Speaker.Speak(); }
    internal readonly partial struct TwoForeignжall_PΔshape : all_PΔshape<ж<TwoForeign>, TwoForeign> { public static @string Speak(ж<TwoForeign> self) => self.Value.Wrap.Speaker.Speak(); }
    internal readonly partial struct Twoжall_PΔshape : all_PΔshape<ж<Two>, Two> { public static @string Speak(ж<Two> self) => self.Value.Hid.Speak(); }
    internal readonly partial struct Tжall_PΔshape : all_PΔshape<ж<T>, T> { public static @string Speak(ж<T> self) => self.Value.DefTwo.Two.Speak(); }
    internal readonly partial struct all_PΔshapeOf<TΔself, T> : all_PΔshape<TΔself, T> where TΔself : all_P<T> { public static @string Speak(TΔself self) => self.Speak(); }
    internal readonly partial struct localжlibꓸSpeakerΔshape : libꓸSpeakerΔshape<ж<main_local>> { public static @string Speak(ж<main_local> self) => self.Value.Wrap.Speaker.Speak(); }
    internal readonly partial struct midꓸAжall_PΔshape : all_PΔshape<ж<global::go.PromotedInterfaceDepth.mid_package.A>, global::go.PromotedInterfaceDepth.mid_package.A> { public static @string Speak(ж<global::go.PromotedInterfaceDepth.mid_package.A> self) => self.Value.Wrap.Speaker.Speak(); }
    internal readonly partial struct midꓸBжall_PΔshape : all_PΔshape<ж<global::go.PromotedInterfaceDepth.mid_package.B>, global::go.PromotedInterfaceDepth.mid_package.B> { public static @string Speak(ж<global::go.PromotedInterfaceDepth.mid_package.B> self) => self.Value.Hid.Value.Speak(); }
    internal readonly partial struct saidByPointerжlibꓸSpeakerΔshape : libꓸSpeakerΔshape<ж<saidByPointer>> { public static @string Speak(ж<saidByPointer> self) => self.Speak(); }
    internal readonly partial struct saidжlibꓸSpeakerΔshape : libꓸSpeakerΔshape<ж<said>> { public static @string Speak(ж<said> self) => global::go.GoReflect.ValueMethodRecv(self, "Speak").Speak(); }
    public interface libꓸSpeakerΔshape<T> { static abstract @string Speak(T self); }
    public readonly partial struct DMжlibꓸSpeakerΔshape : libꓸSpeakerΔshape<ж<DM>> { public static @string Speak(ж<DM> self) => self.Value.Wrap.Speaker.Speak(); }
    public readonly partial struct FжlibꓸSpeakerΔshape : libꓸSpeakerΔshape<ж<F>> { public static @string Speak(ж<F> self) => self.Value.Speaker.Speak(); }
    public readonly partial struct GAжlibꓸSpeakerΔshape<T> : libꓸSpeakerΔshape<ж<GA<T>>> { public static @string Speak(ж<GA<T>> self) => self.Value.Wrap.Speaker.Speak(); }
    public readonly partial struct GFжlibꓸSpeakerΔshape : libꓸSpeakerΔshape<ж<GF>> { public static @string Speak(ж<GF> self) => self.Value.FF.Speaker.Speak(); }
    public readonly partial struct GTжlibꓸSpeakerΔshape : libꓸSpeakerΔshape<ж<GT>> { public static @string Speak(ж<GT> self) => self.Value.FT.Two.Speak(); }
    public readonly partial struct GenжlibꓸSpeakerΔshape<X> : libꓸSpeakerΔshape<ж<Gen<X>>> { public static @string Speak(ж<Gen<X>> self) => self.Value.F.Speaker.Speak(); }
    public readonly partial struct GжlibꓸSpeakerΔshape : libꓸSpeakerΔshape<ж<G>> { public static @string Speak(ж<G> self) => self.Value.F.Speaker.Speak(); }
    public readonly partial struct HPжlibꓸSpeakerΔshape : libꓸSpeakerΔshape<ж<HP>> { public static @string Speak(ж<HP> self) => self.Value.G.Value.F.Speaker.Speak(); }
    public readonly partial struct HжlibꓸSpeakerΔshape : libꓸSpeakerΔshape<ж<H>> { public static @string Speak(ж<H> self) => self.Value.G.F.Speaker.Speak(); }
    public readonly partial struct InMжlibꓸSpeakerΔshape : libꓸSpeakerΔshape<ж<InM>> { public static @string Speak(ж<InM> self) => self.Value.A.Wrap.Speaker.Speak(); }
    public readonly partial struct InPжlibꓸSpeakerΔshape : libꓸSpeakerΔshape<ж<InP>> { public static @string Speak(ж<InP> self) => self.Value.A.Value.Wrap.Speaker.Speak(); }
    public readonly partial struct LOжlibꓸSpeakerΔshape : libꓸSpeakerΔshape<ж<LO>> { public static @string Speak(ж<LO> self) => self.Value.OverDef.Def.Speaker.Speak(); }
    public readonly partial struct LжlibꓸSpeakerΔshape : libꓸSpeakerΔshape<ж<L>> { public static @string Speak(ж<L> self) => self.Value.Def.Speaker.Speak(); }
    public readonly partial struct OOжlibꓸSpeakerΔshape : libꓸSpeakerΔshape<ж<OO>> { public static @string Speak(ж<OO> self) => self.Speak(); }
    public readonly partial struct PжlibꓸSpeakerΔshape : libꓸSpeakerΔshape<ж<P>> { public static @string Speak(ж<P> self) => self.Value.F.Value.Speaker.Speak(); }
    public readonly partial struct TwoForeignжlibꓸSpeakerΔshape : libꓸSpeakerΔshape<ж<TwoForeign>> { public static @string Speak(ж<TwoForeign> self) => self.Value.Wrap.Speaker.Speak(); }
    public readonly partial struct TжlibꓸSpeakerΔshape : libꓸSpeakerΔshape<ж<T>> { public static @string Speak(ж<T> self) => self.Value.DefTwo.Two.Speak(); }
    public readonly partial struct libꓸSpeakerΔshapeOf<T> : libꓸSpeakerΔshape<T> where T : PromotedInterfaceDepth.lib_package.Speaker { public static @string Speak(T self) => self.Speak(); }
    public readonly partial struct midꓸAᴠlibꓸSpeakerΔshape : libꓸSpeakerΔshape<global::go.PromotedInterfaceDepth.mid_package.A> { public static @string Speak(global::go.PromotedInterfaceDepth.mid_package.A self) => self.Wrap.Speaker.Speak(); }
    public readonly partial struct midꓸBжlibꓸSpeakerΔshape : libꓸSpeakerΔshape<ж<global::go.PromotedInterfaceDepth.mid_package.B>> { public static @string Speak(ж<global::go.PromotedInterfaceDepth.mid_package.B> self) => self.Value.Hid.Value.Speak(); }
    // </ShapeWitnesses>
}
