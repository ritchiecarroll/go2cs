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
global using libꓸIDPredicate = go.WitnessTypeOwnConstraint.lib_package.Named<go.WitnessTypeOwnConstraint.lib_package.HasID, go.WitnessTypeOwnConstraint.lib_package.HasIDΔshapeOf<go.WitnessTypeOwnConstraint.lib_package.HasID>>;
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
[assembly: GoDynamicTypeLift("696e746572666163657b5769746e657373547970654f776e436f6e73747261696e742e746872656553656e646572733b205769746e657373547970654f776e436f6e73747261696e742e666f726569676e54776f3b205769746e657373547970654f776e436f6e73747261696e742e666f726569676e53656e6465723b205769746e657373547970654f776e436f6e73747261696e742e656d626564734f746865727d", "forms_S")]
[assembly: GoInlineConstraintLift("ext", 0, "ext_U")]
[assembly: GoInlineConstraintLift("forms", 0, "forms_S")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<@fixed, pipe>]
[assembly: GoImplement<@fixed, respelled>]
[assembly: GoImplement<card, forms_S>]
[assembly: GoImplement<card, genericTwo<slice<@string>>>]
[assembly: GoImplement<card, twoSenders>]
[assembly: GoImplement<go.WitnessTypeOwnConstraint.api_package.HandlerOutputter, go.WitnessTypeOwnConstraint.rotate_package.Rotating_H>]
[assembly: GoImplement<go.WitnessTypeOwnConstraint.api_package.Text, both>(Pointer = true)]
[assembly: GoImplement<go.WitnessTypeOwnConstraint.lib_package.Held<@string, nint>, creator<map<@string, ж<nint>>>>]
[assembly: GoImplement<go.WitnessTypeOwnConstraint.lib_package.Named<go.WitnessTypeOwnConstraint.lib_package.HasID, go.WitnessTypeOwnConstraint.lib_package.HasIDΔshapeOf<go.WitnessTypeOwnConstraint.lib_package.HasID>>, creator<go.WitnessTypeOwnConstraint.lib_package.HasID>>]
[assembly: GoImplement<go.WitnessTypeOwnConstraint.models_package.Tag, go.WitnessTypeOwnConstraint.lib_package.HasID>]
[assembly: GoImplement<ptag, go.WitnessTypeOwnConstraint.lib_package.Both>(Pointer = true)]
[assembly: GoImplement<queue, deep>(Pointer = true)]
[assembly: GoImplement<queue, generic<@string>>(Closed = true, ConstraintProxy = true)]
[assembly: GoImplement<queue, pipe>(Pointer = true)]
[assembly: GoImplement<queue, respelled>(ConstraintProxy = true)]
[assembly: GoImplement<tag, go.WitnessTypeOwnConstraint.lib_package.Both>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.WitnessTypeOwnConstraint.api_package.Text))]
[assembly: GoFieldAccess(typeof(go.WitnessTypeOwnConstraint.lib_package.Branches))]
[assembly: GoFieldAccess(typeof(go.WitnessTypeOwnConstraint.lib_package.pile<,>))]
[assembly: GoFieldAccess(typeof(go.WitnessTypeOwnConstraint.models_package.Branch))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("forwards.go", "forwards.cs", "AAoQgICigAAPGKCUsAANGKCUsAAOGoKUoJTCggAKDtSQlJCU0oKmgoKCgoKCgg==")]
[assembly: GoPositionMap("inplace.go", "inplace.cs", "AA8ggoKCgoKUgpSClIKUgpSAkoKC", "35-35:1", "", "", "", "35:43,36:9")]
[assembly: GoPositionMap("lists.go", "lists.cs", "AAkWgoKCgoKUgoKkgrKUgpSC", "20-20:1")]
[assembly: GoPositionMap("lower.go", "lower.cs", "AA8ggoKCgoKilIKCgpSCgqSCgoKCpIKU", "20-20:1", "21=WitnessTypeOwnConstraint/lib.Funcs[...].Create")]
[assembly: GoPositionMap("main.go", "main.cs", "AAwWgtiClAAIAoKCgpSCgpSCgpSCgpSCgoKmgpSkpKSkvJCUgoKWgoKUgoKClIKUgoKCgoKUgoKCgpSCgoI=")]
[assembly: GoPositionMap("twice.go", "twice.cs", "AEF8gICAopKAgKKCgtiCgvjAgKKgAAsO0qbAgICikILSpMCAosCkgoKCgoI=")]
[assembly: GoPositionMap("twiceforms.go", "twiceforms.cs", "AHeWAdKClMKSgqTAgKLCgpTCgpTCguqigpSCgoKCgrigooKCgoKCAA0EAAoMgoKCgoKmgoKCgoKCgoI=")]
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
    internal partial interface converts<T> {}
    internal partial interface creator<T> {}
    internal partial interface deep {}
    internal partial interface embedsOther {}
    internal partial interface ext_U {}
    internal partial interface finds<V> {}
    internal partial interface foreignSender {}
    internal partial interface foreignTwo {}
    internal partial interface forms_S {}
    internal partial interface generic<T> {}
    internal partial interface genericTwo<V> {}
    internal partial interface maps<K, V> {}
    internal partial interface measures<T> {}
    internal partial interface named {}
    internal partial interface pipe {}
    internal partial interface respelled {}
    internal partial interface sender {}
    internal partial interface sender2 {}
    internal partial interface sender3 {}
    internal partial interface sink {}
    internal partial interface source {}
    internal partial interface stringish {}
    internal partial interface threeSenders {}
    internal partial interface twoSenders {}
    internal partial interface wider {}
    internal partial struct @fixed {}
    internal partial struct card {}
    [GoTypeArgs("S")] [GoValueClone("s")] internal partial struct embeds<S, SΔembedsOther> {}
    [GoTypeArgs("S")] [GoValueClone("s")] internal partial struct foreign2<S, SΔforeignTwo> {}
    [GoTypeArgs("S")] [GoValueClone("s")] internal partial struct foreign<S, SΔforeignSender> {}
    [GoTypeArgs("V", "S")] [GoValueClone("s")] internal partial struct lookup<V, S, SΔgenericTwo> {}
    internal partial struct note {}
    internal partial struct post {}
    internal partial struct ptag {}
    internal partial struct queue {}
    internal partial struct tag {}
    [GoTypeArgs("S")] [GoValueClone("s")] internal partial struct three<S, SΔthreeSenders> {}
    [GoTypeArgs("S")] [GoValueClone("Δchannel", "other")] internal partial struct tunnel<S, SΔdeep, SΔpipe> {}
    [GoTypeArgs("S")] [GoValueClone("s")] internal partial struct two<S, SΔtwoSenders> {}
    [GoTypeArgs("S")] [GoValueClone("s")] internal partial struct Δchannel<S, SΔpipe> {}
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
    internal interface deepΔshape<T> : pipeΔshape<T>, sourceΔshape<T>, namedΔshape<T> { new static abstract error Close(T self); }
    internal interface embedsOtherΔshape<T> : senderΔshape<T>, widerΔshape<T> {  }
    internal interface ext_UΔshape<T> { static abstract @string String(T self); }
    internal interface findsΔshape<T, V> { static abstract (V, bool) Find(T self, @string p0); static abstract @string Name(T self); }
    internal interface foreignSenderΔshape<T> : senderΔshape<T> { static abstract nint Len(T self); }
    internal interface foreignTwoΔshape<T> : sender3Δshape<T> { static abstract @string Label(T self); static abstract nint Len(T self); static abstract nint Size(T self); }
    internal interface forms_SΔshape<T> : threeSendersΔshape<T>, foreignTwoΔshape<T>, foreignSenderΔshape<T>, embedsOtherΔshape<T> { new static abstract nint Len(T self); new static abstract (nint, error) Send(T self, @string to, params global::go.variadic<@string> words); new static abstract nint Size(T self); }
    internal interface genericTwoΔshape<T, V> : mapsΔshape<T, @string, V>, findsΔshape<T, V> { new static abstract (V, bool) Find(T self, @string p0); }
    internal interface mapsΔshape<T, K, V> { static abstract (V, bool) Find(T self, K p0); static abstract nint Len(T self); }
    internal interface namedΔshape<T> { static abstract error Close(T self); static abstract @string Name(T self); }
    internal interface pipeΔshape<T> : sourceΔshape<T>, sinkΔshape<T> { new static abstract error Close(T self); }
    internal interface sender2Δshape<T> { static abstract (nint, error) Send(T self, @string to, params global::go.variadic<@string> words); static abstract nint Size(T self); }
    internal interface sender3Δshape<T> { static abstract @string Mark(T self); static abstract (nint, error) Send(T self, @string to, params global::go.variadic<@string> words); }
    internal interface senderΔshape<T> { static abstract @string Name(T self); static abstract (nint, error) Send(T self, @string to, params global::go.variadic<@string> words); }
    internal interface sinkΔshape<T> { static abstract error Close(T self); static abstract void Put(T self, nint n); }
    internal interface sourceΔshape<T> { static abstract error Close(T self); static abstract nint Next(T self); }
    internal interface stringishΔshape<T> { static abstract @string String(T self); }
    internal interface threeSendersΔshape<T> : senderΔshape<T>, sender2Δshape<T>, sender3Δshape<T> { new static abstract (nint, error) Send(T self, @string to, params global::go.variadic<@string> words); }
    internal interface twoSendersΔshape<T> : senderΔshape<T>, sender2Δshape<T> { new static abstract (nint, error) Send(T self, @string to, params global::go.variadic<@string> words); }
    internal interface widerΔshape<T> : senderΔshape<T> { static abstract nint Len(T self); }
    internal readonly partial struct deepΔshapeOf<T> : deepΔshape<T> where T : deep { public static error Close(T self) => self.Close(); public static @string Name(T self) => self.Name(); public static nint Next(T self) => self.Next(); public static void Put(T self, nint n) => self.Put(n); }
    internal readonly partial struct embedsOtherΔshapeOf<T> : embedsOtherΔshape<T> where T : embedsOther { public static nint Len(T self) => self.Len(); public static @string Name(T self) => self.Name(); public static (nint, error) Send(T self, @string to, params global::go.variadic<@string> words) => self.Send(to, words); }
    internal readonly partial struct ext_UΔshapeOf<T> : ext_UΔshape<T> where T : ext_U { public static @string String(T self) => self.String(); }
    internal readonly partial struct ext_UΔshapeViastringish<T, W> : ext_UΔshape<T> where W : struct, stringishΔshape<T> { public static @string String(T self) => W.String(self); }
    internal readonly partial struct findsΔshapeOf<T, V> : findsΔshape<T, V> where T : finds<V> { public static (V, bool) Find(T self, @string p0) => self.Find(p0); public static @string Name(T self) => self.Name(); }
    internal readonly partial struct foreignSenderΔshapeOf<T> : foreignSenderΔshape<T> where T : foreignSender { public static nint Len(T self) => self.Len(); public static @string Name(T self) => self.Name(); public static (nint, error) Send(T self, @string to, params global::go.variadic<@string> words) => self.Send(to, words); }
    internal readonly partial struct foreignTwoΔshapeOf<T> : foreignTwoΔshape<T> where T : foreignTwo { public static @string Label(T self) => self.Label(); public static nint Len(T self) => self.Len(); public static @string Mark(T self) => self.Mark(); public static (nint, error) Send(T self, @string to, params global::go.variadic<@string> words) => self.Send(to, words); public static nint Size(T self) => self.Size(); }
    internal readonly partial struct forms_SΔshapeOf<T> : forms_SΔshape<T> where T : forms_S { public static @string Label(T self) => self.Label(); public static nint Len(T self) => self.Len(); public static @string Mark(T self) => self.Mark(); public static @string Name(T self) => self.Name(); public static (nint, error) Send(T self, @string to, params global::go.variadic<@string> words) => self.Send(to, words); public static nint Size(T self) => self.Size(); }
    internal readonly partial struct genericTwoΔshapeOf<T, V> : genericTwoΔshape<T, V> where T : genericTwo<V> { public static (V, bool) Find(T self, @string p0) => self.Find(p0); public static nint Len(T self) => self.Len(); public static @string Name(T self) => self.Name(); }
    internal readonly partial struct mapsΔshapeOf<T, K, V> : mapsΔshape<T, K, V> where T : maps<K, V> { public static (V, bool) Find(T self, K p0) => self.Find(p0); public static nint Len(T self) => self.Len(); }
    internal readonly partial struct namedΔshapeOf<T> : namedΔshape<T> where T : named { public static error Close(T self) => self.Close(); public static @string Name(T self) => self.Name(); }
    internal readonly partial struct noteжfmtꓸStringerΔshape : fmtꓸStringerΔshape<ж<note>> { public static @string String(ж<note> self) => self.String(); }
    internal readonly partial struct noteжstringishΔshape : stringishΔshape<ж<note>> { public static @string String(ж<note> self) => self.String(); }
    internal readonly partial struct pipeΔshapeOf<T> : pipeΔshape<T> where T : pipe { public static error Close(T self) => self.Close(); public static nint Next(T self) => self.Next(); public static void Put(T self, nint n) => self.Put(n); }
    internal readonly partial struct postжembedsOtherΔshape : embedsOtherΔshape<ж<post>> { public static nint Len(ж<post> self) => self.Len(); public static @string Name(ж<post> self) => self.Name(); public static (nint, error) Send(ж<post> self, @string to, params global::go.variadic<@string> words) => self.Send(to, words); }
    internal readonly partial struct postжforeignSenderΔshape : foreignSenderΔshape<ж<post>> { public static nint Len(ж<post> self) => self.Len(); public static @string Name(ж<post> self) => self.Name(); public static (nint, error) Send(ж<post> self, @string to, params global::go.variadic<@string> words) => self.Send(to, words); }
    internal readonly partial struct postжforeignTwoΔshape : foreignTwoΔshape<ж<post>> { public static @string Label(ж<post> self) => self.Label(); public static nint Len(ж<post> self) => self.Len(); public static @string Mark(ж<post> self) => self.Mark(); public static (nint, error) Send(ж<post> self, @string to, params global::go.variadic<@string> words) => self.Send(to, words); public static nint Size(ж<post> self) => self.Size(); }
    internal readonly partial struct postжforms_SΔshape : forms_SΔshape<ж<post>> { public static @string Label(ж<post> self) => self.Label(); public static nint Len(ж<post> self) => self.Len(); public static @string Mark(ж<post> self) => self.Mark(); public static @string Name(ж<post> self) => self.Name(); public static (nint, error) Send(ж<post> self, @string to, params global::go.variadic<@string> words) => self.Send(to, words); public static nint Size(ж<post> self) => self.Size(); }
    internal readonly partial struct postжgenericTwoΔshape : genericTwoΔshape<ж<post>, nint> { public static (nint, bool) Find(ж<post> self, @string p0) => self.Find(p0); public static nint Len(ж<post> self) => self.Len(); public static @string Name(ж<post> self) => self.Name(); }
    internal readonly partial struct postжthreeSendersΔshape : threeSendersΔshape<ж<post>> { public static @string Mark(ж<post> self) => self.Mark(); public static @string Name(ж<post> self) => self.Name(); public static (nint, error) Send(ж<post> self, @string to, params global::go.variadic<@string> words) => self.Send(to, words); public static nint Size(ж<post> self) => self.Size(); }
    internal readonly partial struct postжtwoSendersΔshape : twoSendersΔshape<ж<post>> { public static @string Name(ж<post> self) => self.Name(); public static (nint, error) Send(ж<post> self, @string to, params global::go.variadic<@string> words) => self.Send(to, words); public static nint Size(ж<post> self) => self.Size(); }
    internal readonly partial struct queueжdeepΔshape : deepΔshape<ж<queue>> { public static error Close(ж<queue> self) => self.Close(); public static @string Name(ж<queue> self) => self.Name(); public static nint Next(ж<queue> self) => self.Next(); public static void Put(ж<queue> self, nint n) => self.Put(n); }
    internal readonly partial struct queueжpipeΔshape : pipeΔshape<ж<queue>> { public static error Close(ж<queue> self) => self.Close(); public static nint Next(ж<queue> self) => self.Next(); public static void Put(ж<queue> self, nint n) => self.Put(n); }
    internal readonly partial struct sender2ΔshapeOf<T> : sender2Δshape<T> where T : sender2 { public static (nint, error) Send(T self, @string to, params global::go.variadic<@string> words) => self.Send(to, words); public static nint Size(T self) => self.Size(); }
    internal readonly partial struct sender3ΔshapeOf<T> : sender3Δshape<T> where T : sender3 { public static @string Mark(T self) => self.Mark(); public static (nint, error) Send(T self, @string to, params global::go.variadic<@string> words) => self.Send(to, words); }
    internal readonly partial struct senderΔshapeOf<T> : senderΔshape<T> where T : sender { public static @string Name(T self) => self.Name(); public static (nint, error) Send(T self, @string to, params global::go.variadic<@string> words) => self.Send(to, words); }
    internal readonly partial struct sinkΔshapeOf<T> : sinkΔshape<T> where T : sink { public static error Close(T self) => self.Close(); public static void Put(T self, nint n) => self.Put(n); }
    internal readonly partial struct sourceΔshapeOf<T> : sourceΔshape<T> where T : source { public static error Close(T self) => self.Close(); public static nint Next(T self) => self.Next(); }
    internal readonly partial struct stringishΔshapeOf<T> : stringishΔshape<T> where T : stringish { public static @string String(T self) => self.String(); }
    internal readonly partial struct threeSendersΔshapeOf<T> : threeSendersΔshape<T> where T : threeSenders { public static @string Mark(T self) => self.Mark(); public static @string Name(T self) => self.Name(); public static (nint, error) Send(T self, @string to, params global::go.variadic<@string> words) => self.Send(to, words); public static nint Size(T self) => self.Size(); }
    internal readonly partial struct twoSendersΔshapeOf<T> : twoSendersΔshape<T> where T : twoSenders { public static @string Name(T self) => self.Name(); public static (nint, error) Send(T self, @string to, params global::go.variadic<@string> words) => self.Send(to, words); public static nint Size(T self) => self.Size(); }
    internal readonly partial struct widerΔshapeOf<T> : widerΔshape<T> where T : wider { public static nint Len(T self) => self.Len(); public static @string Name(T self) => self.Name(); public static (nint, error) Send(T self, @string to, params global::go.variadic<@string> words) => self.Send(to, words); }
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
