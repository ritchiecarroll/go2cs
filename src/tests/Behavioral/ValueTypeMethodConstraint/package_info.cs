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
[assembly: GoDynamicTypeLift("696e746572666163657b537472696e67282920737472696e677d", "inline_S")]
[assembly: GoInlineConstraintLift("inline", 0, "inline_S")]
[assembly: GoInlineConstraintLift("inlineSelf", 0, "inlineSelf_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<HandlerFunc, Server>]
[assembly: GoImplement<Pipe<nint>, does<nint>>]
[assembly: GoImplement<go.net.netip_package.Addr, namer>]
[assembly: GoImplement<own, Equaler<own>>]
[assembly: GoImplement<own, fmt_package.Stringer>]
[assembly: GoImplement<own, inlineSelf_T<own>>]
[assembly: GoImplement<own, inline_S>]
[assembly: GoImplement<own, namer>]
[assembly: GoImplement<time_package.Duration, fmt_package.Stringer>]
[assembly: GoImplement<time_package.Duration, inline_S>]
[assembly: GoImplement<time_package.Month, fmt_package.Stringer>]
[assembly: GoImplement<time_package.Weekday, fmt_package.Stringer>]
[assembly: GoImplement<time_package.Weekday, namer>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(table<,>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABAi/ILYlMKCgqbqkNSQ1JCU0oKmwKSQlJCUwKSigqbCkqbCgpSkpJQACRCQlJDIwAAICKCk0oKUzNiQlJSUgoKCgoKCgoKCgoKCgoKCkoKCgoKCgpSCgoKC", "66-66:1;134-134:1;140-140:2;144-144:3;146-146:4")]
// </GoSourcePositionMaps>

namespace go;

using go.net;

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
    internal partial interface does<T> {}
    internal partial interface inlineSelf_T<T> {}
    internal partial interface inline_S {}
    internal partial interface namer {}
    internal partial struct own {}
    internal partial struct ptr {}
    [GoTypeArgs("S")] internal partial struct set<S, SΔStringer> {}
    [GoTypeArgs("S")] [GoValueClone("s")] internal partial struct table<S, SΔServer> {}
    [GoTypeArgs("S")] [GoValueClone("table")] internal partial struct twice<S, SΔServer> {}
    public partial interface Equaler<T> {}
    public partial interface Server {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸnetip() => builtin.initPackage(typeof(net.netip_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface doesΔshape<TΔself, T> { static abstract T Do(TΔself self, T p0); }
    internal interface inlineSelf_TΔshape<TΔself, T> { static abstract bool Equal(TΔself self, T p0); }
    internal interface inline_SΔshape<T> { static abstract @string String(T self); }
    internal interface namerΔshape<T> { static abstract @string String(T self); }
    internal readonly partial struct PipeᴠdoesΔshape<T> : doesΔshape<Pipe<T>, T> { public static T Do(Pipe<T> self, T p0) => self.Do(p0); }
    internal readonly partial struct doesΔshapeOf<TΔself, T> : doesΔshape<TΔself, T> where TΔself : does<T> { public static T Do(TΔself self, T p0) => self.Do(p0); }
    internal readonly partial struct inlineSelf_TΔshapeOf<TΔself, T> : inlineSelf_TΔshape<TΔself, T> where TΔself : inlineSelf_T<T> { public static bool Equal(TΔself self, T p0) => self.Equal(p0); }
    internal readonly partial struct inline_SΔshapeOf<T> : inline_SΔshape<T> where T : inline_S { public static @string String(T self) => self.String(); }
    internal readonly partial struct namerΔshapeOf<T> : namerΔshape<T> where T : namer { public static @string String(T self) => self.String(); }
    internal readonly partial struct netipꓸAddrᴠnamerΔshape : namerΔshape<global::go.net.netip_package.Addr> { public static @string String(global::go.net.netip_package.Addr self) => self.String(); }
    internal readonly partial struct ptrжfmtꓸStringerΔshape : fmtꓸStringerΔshape<ж<ptr>> { public static @string String(ж<ptr> self) => self.String(); }
    internal readonly partial struct ptrжinline_SΔshape : inline_SΔshape<ж<ptr>> { public static @string String(ж<ptr> self) => self.String(); }
    internal readonly partial struct timeꓸDurationᴠinline_SΔshape : inline_SΔshape<global::go.time_package.Duration> { public static @string String(global::go.time_package.Duration self) => self.String(); }
    internal readonly partial struct timeꓸTimeᴠinlineSelf_TΔshape : inlineSelf_TΔshape<global::go.time_package.Time, global::go.time_package.Time> { public static bool Equal(global::go.time_package.Time self, global::go.time_package.Time p0) => self.Equal(p0); }
    internal readonly partial struct timeꓸWeekdayᴠnamerΔshape : namerΔshape<global::go.time_package.Weekday> { public static @string String(global::go.time_package.Weekday self) => self.String(); }
    public interface EqualerΔshape<TΔself, T> { static abstract bool Equal(TΔself self, T p0); }
    public interface ServerΔshape<T> { static abstract nint Serve(T self, nint p0); }
    public interface fmtꓸStringerΔshape<T> { static abstract @string String(T self); }
    public readonly partial struct EqualerΔshapeOf<TΔself, T> : EqualerΔshape<TΔself, T> where TΔself : Equaler<T> { public static bool Equal(TΔself self, T p0) => self.Equal(p0); }
    public readonly partial struct HandlerFuncᴠServerΔshape : ServerΔshape<HandlerFunc> { public static nint Serve(HandlerFunc self, nint p0) => self.Serve(p0); }
    public readonly partial struct ServerΔshapeOf<T> : ServerΔshape<T> where T : Server { public static nint Serve(T self, nint p0) => self.Serve(p0); }
    public readonly partial struct fmtꓸStringerΔshapeOf<T> : fmtꓸStringerΔshape<T> where T : fmt_package.Stringer { public static @string String(T self) => self.String(); }
    public readonly partial struct netipꓸAddrᴠfmtꓸStringerΔshape : fmtꓸStringerΔshape<global::go.net.netip_package.Addr> { public static @string String(global::go.net.netip_package.Addr self) => self.String(); }
    public readonly partial struct timeꓸDurationᴠfmtꓸStringerΔshape : fmtꓸStringerΔshape<global::go.time_package.Duration> { public static @string String(global::go.time_package.Duration self) => self.String(); }
    public readonly partial struct timeꓸMonthᴠfmtꓸStringerΔshape : fmtꓸStringerΔshape<global::go.time_package.Month> { public static @string String(global::go.time_package.Month self) => self.String(); }
    public readonly partial struct timeꓸTimeᴠEqualerΔshape : EqualerΔshape<global::go.time_package.Time, global::go.time_package.Time> { public static bool Equal(global::go.time_package.Time self, global::go.time_package.Time p0) => self.Equal(p0); }
    public readonly partial struct timeꓸWeekdayᴠfmtꓸStringerΔshape : fmtꓸStringerΔshape<global::go.time_package.Weekday> { public static @string String(global::go.time_package.Weekday self) => self.String(); }
    // </ShapeWitnesses>
}
