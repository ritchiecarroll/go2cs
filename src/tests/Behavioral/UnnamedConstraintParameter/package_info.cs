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
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoForeignPromotion(typeof(Holds<>), "name", "Has")]
[assembly: GoForeignPromotion(typeof(go.UnnamedConstraintParameter.api_package.Has), "name")]
[assembly: GoImplement(typeof(EmbF<>), typeof(go.UnnamedConstraintParameter.base_package.Namer), Promoted = true)]
[assembly: GoImplement(typeof(HidM), typeof(Marker<>))]
[assembly: GoImplement(typeof(HidM), typeof(go.UnnamedConstraintParameter.lib_package.Marker<>))]
[assembly: GoImplement(typeof(Plain), typeof(Marker<>))]
[assembly: GoImplement(typeof(Plain), typeof(Two<,>))]
[assembly: GoImplement(typeof(Plain), typeof(go.UnnamedConstraintParameter.lib_package.Marker<>))]
[assembly: GoImplement(typeof(Said), typeof(Marker<>))]
[assembly: GoImplement(typeof(Said), typeof(go.UnnamedConstraintParameter.api_package.Free<>))]
[assembly: GoImplement(typeof(Said), typeof(go.UnnamedConstraintParameter.api_package.Marker<>))]
[assembly: GoImplement(typeof(Said), typeof(go.UnnamedConstraintParameter.api_package.Num<>))]
[assembly: GoImplement(typeof(Said), typeof(go.UnnamedConstraintParameter.lib_package.Marker<>))]
[assembly: GoImplement(typeof(go.UnnamedConstraintParameter.api_package.Has), typeof(go.UnnamedConstraintParameter.api_package.Hid<>))]
[assembly: GoImplement(typeof(outer), typeof(Marker<>))]
[assembly: GoImplement(typeof(time_package.Duration), typeof(Stringish<>))]
[assembly: GoImplement(typeof(time_package.Weekday), typeof(Stringish<>))]
[assembly: GoImplement(typeof(val), typeof(Marker<>))]
[assembly: GoImplement<Count<nint>, Marker<nint>>]
[assembly: GoImplement<Far<nint>, Marker<nint>>]
[assembly: GoImplement<Far<nint>, Two<nint, nint>>]
[assembly: GoImplement<HidM, Marker<@string>>]
[assembly: GoImplement<Holds<nint>, go.UnnamedConstraintParameter.api_package.Hid<@string>>(Pointer = true)]
[assembly: GoImplement<Holds<nint>, go.UnnamedConstraintParameter.api_package.Hid<@string>>]
[assembly: GoImplement<Holds<nint>, go.UnnamedConstraintParameter.api_package.Hid<nint>>]
[assembly: GoImplement<Near<nint>, Marker<nint>>]
[assembly: GoImplement<Own<nint>, Marker<nint>>]
[assembly: GoImplement<Plain, Marker<@string>>]
[assembly: GoImplement<Plain, Marker<nint>>]
[assembly: GoImplement<Plain, Marker<rune>>]
[assembly: GoImplement<Plain, Two<nint, bool>>]
[assembly: GoImplement<Self1<nint>, Mixed<nint>>]
[assembly: GoImplement<crate<bool>, marker<bool>>(Pointer = true)]
[assembly: GoImplement<crate<nint>, marker<nint>>(Pointer = true)]
[assembly: GoImplement<far<bool>, marker<bool>>]
[assembly: GoImplement<far<nint>, marker<nint>>]
[assembly: GoImplement<go.UnnamedConstraintParameter.api_package.Has, go.UnnamedConstraintParameter.api_package.Hid<nint>>]
[assembly: GoImplement<go.UnnamedConstraintParameter.base_package.Tag, go.UnnamedConstraintParameter.base_package.Namer>]
[assembly: GoImplement<outer, Marker<@string>>]
[assembly: GoImplement<thing, marker<@string>>(Pointer = true)]
[assembly: GoImplement<thing, marker<bool>>(Pointer = true, Ordinal = 2)]
[assembly: GoImplement<thing, marker<nint>>(Pointer = true, Ordinal = 3)]
[assembly: GoImplement<time_package.Duration, fmt_package.Stringer>]
[assembly: GoImplement<time_package.Weekday, fmt_package.Stringer>]
[assembly: GoImplement<val, Marker<@string>>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Count2))]
[assembly: GoFieldAccess(typeof(go.UnnamedConstraintParameter.lib_package.Holder<,,>))]
[assembly: GoFieldAccess(typeof(item))]
[assembly: GoFieldAccess(typeof(thing))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("embeds.go", "embeds.cs", "AC1QgoKCpoKUgoKCkpKCgpKSkoKSkoKSkpKSpIKCgoKCgoKCgoKCgg==", "41-45:1;52-52:1;53-53:2;54-54:3;55-55:4;56-56:5;57-57:6;58-58:7;59-59:8;60-60:9;61-61:10;62-62:11;63-63:12;64-64:13;65-65:14;66-66:15;67-67:16", "", "", "", "47:39,48:9")]
[assembly: GoPositionMap("funcs.go", "funcs.cs", "ABMikoCAopTAosCioqaCgoKCgoKCggAICpA=", "24-24:1;24-24:2;24-24:3;28-28:1;29-29:2;32-32:3;32-32:4")]
[assembly: GoPositionMap("main.go", "main.cs", "ACI6lKCigoKSgICigICkwKLgotKClJTCgoKSpICA6NCkgoKCgoKCgqaCgoKCgoKCgoKCgoKCgoKCgoKCgoI=")]
[assembly: GoPositionMap("packages.go", "packages.cs", "ABUmoKKAgKTQpIKCgoKCgoKCgoKC", "25-25:1")]
[assembly: GoPositionMap("pointers.go", "pointers.cs", "AAwYooKUggAKEtiU0oKUlILCgoKCkuqgooKCpoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKAkoKC", "76-80:1;77-77:1.1", "", "100=Invoke/1/1/4", "", "101:50,102:13")]
[assembly: GoPositionMap("self.go", "self.cs", "AA0SoOiUkIKQktDu0KSCgoI=")]
[assembly: GoPositionMap("unexported.go", "unexported.cs", "AA4YoKLYgtiSgICk0AAICJCUoKSCgoKCgg==")]
// </GoSourcePositionMaps>

namespace go;

using go.UnnamedConstraintParameter;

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
    internal partial interface marker<U> {}
    [GoValueClone("e")] internal partial struct box<E> {}
    [GoValueClone("e")] internal partial struct crate<E> {}
    [GoValueClone("e")] internal partial struct far<E> {}
    [GoTypeArgs("T", "U")] [GoValueClone("t")] internal partial struct held<T, U, TΔmarker> {}
    internal partial struct item {}
    internal partial struct outer {}
    internal partial struct own {}
    internal partial struct thing {}
    internal partial struct val {}
    public partial interface Key<K, V> {}
    public partial interface Marker<U> {}
    public partial interface Mixed<U> {}
    public partial interface Same<T> {}
    public partial interface Stringish<E> {}
    public partial interface Two<A, B> {}
    public partial struct Count2 {}
    public partial struct Count<E> {}
    [GoValueClone("ΔE")] public partial struct Crate<E> {}
    [GoValueClone("ΔE")] public partial struct EmbA<E> {}
    [GoValueClone("ΔE")] public partial struct EmbB<E> {}
    [GoValueClone("G")] public partial struct EmbC<E> {}
    public partial struct EmbD<E> {}
    [GoValueClone("ΔE")] public partial struct EmbF<E> {}
    [GoValueClone("ΔE")] public partial struct EmbG<E> {}
    [GoValueClone("ΔE")] public partial struct EmbH<E> {}
    [GoValueClone("ΔE")] public partial struct EmbI<E> {}
    [GoValueClone("EmbA")] public partial struct EmbJ<E> {}
    [GoValueClone("ΔE")] public partial struct Far<E> {}
    [GoValueClone("ΔE")] public partial struct HidF<E> {}
    [GoValueClone("ΔE")] public partial struct HidL<E> {}
    public partial struct HidM {}
    [GoValueClone("ΔE")] public partial struct HidP<E> {}
    [GoValueClone("ΔE")] public partial struct Holds<E> {}
    public partial struct List<E> {}
    [GoTypeArgs("T", "U")] [GoValueClone("ΔT")] public partial struct Marked<T, U, TΔMarker> {}
    [GoValueClone("e")] public partial struct Near<E> {}
    public partial struct Num<E> {}
    [GoValueClone("ΔE")] public partial struct Own<E> {}
    public partial struct Plain {}
    public partial struct Reg<T, U> {}
    [GoValueClone("e")] public partial struct Self1<E> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸUnnamedConstraintParameterꓸapi() => builtin.initPackage(typeof(UnnamedConstraintParameter.api_package));
    [GoInit] internal static void initᴛᴛimportꓸUnnamedConstraintParameterꓸbase() => builtin.initPackage(typeof(UnnamedConstraintParameter.base_package));
    [GoInit] internal static void initᴛᴛimportꓸUnnamedConstraintParameterꓸlib() => builtin.initPackage(typeof(UnnamedConstraintParameter.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸUnnamedConstraintParameterꓸmid() => builtin.initPackage(typeof(UnnamedConstraintParameter.mid_package));
    [GoInit] internal static void initᴛᴛimportꓸUnnamedConstraintParameterꓸover() => builtin.initPackage(typeof(UnnamedConstraintParameter.over_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    [GoInit] internal static void initᴛᴛUnnamedConstraintParameter_api_package_Has_UnnamedConstraintParameter_api_package_Hid_nint_() => global::go.AdapterRegistry.Register(typeof(UnnamedConstraintParameter.api_package.Has), typeof(UnnamedConstraintParameter.api_package.Hid<nint>), static value => new api_HasᴠHid(((UnnamedConstraintParameter.api_package.Has)value)));
    [GoInit] internal static void initᴛᴛж_Holds_nint_UnnamedConstraintParameter_api_package_Hid_string_() => global::go.AdapterRegistry.Register(typeof(ж<Holds<nint>>), typeof(UnnamedConstraintParameter.api_package.Hid<@string>), static value => new HoldsжHid<nint>(((ж<Holds<nint>>)value)));
    [GoInit] internal static void initᴛᴛж_crate_bool_marker_bool_() => global::go.AdapterRegistry.Register(typeof(ж<crate<bool>>), typeof(marker<bool>), static value => new crateжmarker<bool>(((ж<crate<bool>>)value)));
    [GoInit] internal static void initᴛᴛж_crate_nint_marker_nint_() => global::go.AdapterRegistry.Register(typeof(ж<crate<nint>>), typeof(marker<nint>), static value => new crateжmarker<nint>(((ж<crate<nint>>)value)));
    internal interface markerΔshape<T, U> { static abstract nint Up(T self, nint p0); static abstract @string name(T self); }
    internal readonly partial struct markerΔshapeDyn<T, U> : markerΔshape<T, U> { public static nint Up(T self, nint p0) => global::go.golib.GoShapeWitness.As<T, marker<U>>(self).Up(p0); public static @string name(T self) => global::go.golib.GoShapeWitness.As<T, marker<U>>(self).name(); }
    internal readonly partial struct markerΔshapeOf<T, U> : markerΔshape<T, U> where T : marker<U> { public static nint Up(T self, nint p0) => self.Up(p0); public static @string name(T self) => self.name(); }
    internal readonly partial struct ownжSameΔshape : SameΔshape<ж<own>, ж<own>> { public static @string Name(ж<own> self) => self.Name(); }
    public interface KeyΔshape<T, K, V> { static abstract @string Get(T self, V p0); }
    public interface MarkerΔshape<T, U> { static abstract @string Name(T self); }
    public interface MixedΔshape<T, U> { static abstract @string Name(T self); }
    public interface SameΔshape<TΔself, T> { static abstract @string Name(TΔself self); }
    public interface StringishΔshape<T, E> { static abstract @string String(T self); }
    public interface TwoΔshape<T, A, B> { static abstract @string Name(T self); }
    public interface apiꓸMarkerΔshape<T, U> { static abstract @string Name(T self); }
    public interface fmtꓸStringerΔshape<T> { static abstract @string String(T self); }
    public readonly partial struct GenᴠMarkerΔshape<U, UΔMarker> : MarkerΔshape<Gen<U>, UΔMarker> { public static @string Name(Gen<U> self) => self.Name(); }
    public readonly partial struct GenᴠlibꓸMarkerΔshape<U, UΔMarker> : UnnamedConstraintParameter.lib_package.MarkerΔshape<Gen<U>, UΔMarker> { public static @string Name(Gen<U> self) => self.Name(); }
    public readonly partial struct GetSaidᴠKeyΔshape<K> : KeyΔshape<GetSaid, K, nint> { public static @string Get(GetSaid self, nint p0) => self.Get(p0); }
    public readonly partial struct KeyΔshapeOf<T, K, V> : KeyΔshape<T, K, V> where T : Key<K, V> { public static @string Get(T self, V p0) => self.Get(p0); }
    public readonly partial struct MarkerΔshapeDyn<T, U> : MarkerΔshape<T, U> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct MarkerΔshapeOf<T, U> : MarkerΔshape<T, U> where T : Marker<U> { public static @string Name(T self) => self.Name(); }
    public readonly partial struct MixedΔshapeDyn<T, U> : MixedΔshape<T, U> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct MixedΔshapeOf<T, U> : MixedΔshape<T, U> where T : Mixed<U> { public static @string Name(T self) => self.Name(); }
    public readonly partial struct SaidᴠMarkerΔshape<U> : MarkerΔshape<Said, U> { public static @string Name(Said self) => self.Name(); }
    public readonly partial struct SaidᴠapiꓸMarkerΔshape<U> : apiꓸMarkerΔshape<Said, U> { public static @string Name(Said self) => self.Name(); }
    public readonly partial struct SaidᴠlibꓸMarkerΔshape<U> : UnnamedConstraintParameter.lib_package.MarkerΔshape<Said, U> { public static @string Name(Said self) => self.Name(); }
    public readonly partial struct SaidᴠoverꓸapiꓸFreeΔshape<U> : global::go.UnnamedConstraintParameter.over_package.apiꓸFreeΔshape<Said, U> { public static @string Name(Said self) => self.Name(); }
    public readonly partial struct SaidᴠoverꓸapiꓸMarkerΔshape<U> : global::go.UnnamedConstraintParameter.over_package.apiꓸMarkerΔshape<Said, U> { public static @string Name(Said self) => self.Name(); }
    public readonly partial struct SaidᴠoverꓸapiꓸNumΔshape<U> : global::go.UnnamedConstraintParameter.over_package.apiꓸNumΔshape<Said, U> { public static @string Name(Said self) => self.Name(); }
    public readonly partial struct SameΔshapeDyn<TΔself, T> : SameΔshape<TΔself, T> { static global::System.Func<TΔself, @string> ᴛName; public static @string Name(TΔself self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(TΔself), "Name")(self); }
    public readonly partial struct SameΔshapeOf<TΔself, T> : SameΔshape<TΔself, T> where TΔself : Same<T> { public static @string Name(TΔself self) => self.Name(); }
    public readonly partial struct StringishΔshapeOf<T, E> : StringishΔshape<T, E> where T : Stringish<E> { public static @string String(T self) => self.String(); }
    public readonly partial struct TwoΔshapeDyn<T, A, B> : TwoΔshape<T, A, B> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct TwoΔshapeOf<T, A, B> : TwoΔshape<T, A, B> where T : Two<A, B> { public static @string Name(T self) => self.Name(); }
    public readonly partial struct apiꓸMarkerΔshapeDyn<T, U> : apiꓸMarkerΔshape<T, U> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct apiꓸMarkerΔshapeOf<T, U> : apiꓸMarkerΔshape<T, U> where T : UnnamedConstraintParameter.api_package.Marker<U> { public static @string Name(T self) => self.Name(); }
    public readonly partial struct fmtꓸStringerΔshapeOf<T> : fmtꓸStringerΔshape<T> where T : fmt_package.Stringer { public static @string String(T self) => self.String(); }
    public readonly partial struct libꓸBoxᴠMarkerΔshape<E, U> : MarkerΔshape<global::go.UnnamedConstraintParameter.lib_package.Box<E>, U> { public static @string Name(global::go.UnnamedConstraintParameter.lib_package.Box<E> self) => self.Name(); }
    public readonly partial struct midꓸFarHidᴠMarkerΔshape<E, U> : MarkerΔshape<global::go.UnnamedConstraintParameter.mid_package.FarHid<E>, U> { public static @string Name(global::go.UnnamedConstraintParameter.mid_package.FarHid<E> self) => self.Hid.Name(); }
    public readonly partial struct midꓸFarLowᴠMarkerΔshape<E, U> : MarkerΔshape<global::go.UnnamedConstraintParameter.mid_package.FarLow<E>, U> { public static @string Name(global::go.UnnamedConstraintParameter.mid_package.FarLow<E> self) => self.Name(); }
    public readonly partial struct timeꓸDurationᴠStringishΔshape<E> : StringishΔshape<global::go.time_package.Duration, E> { public static @string String(global::go.time_package.Duration self) => self.String(); }
    public readonly partial struct timeꓸDurationᴠfmtꓸStringerΔshape : fmtꓸStringerΔshape<global::go.time_package.Duration> { public static @string String(global::go.time_package.Duration self) => self.String(); }
    public readonly partial struct timeꓸWeekdayᴠStringishΔshape<E> : StringishΔshape<global::go.time_package.Weekday, E> { public static @string String(global::go.time_package.Weekday self) => self.String(); }
    public readonly partial struct timeꓸWeekdayᴠfmtꓸStringerΔshape : fmtꓸStringerΔshape<global::go.time_package.Weekday> { public static @string String(global::go.time_package.Weekday self) => self.String(); }
    // </ShapeWitnesses>
}
