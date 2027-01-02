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
using lib = go.ConstraintStructEmbeddedInterface.lib_package;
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
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(g1<>), typeof(go.ConstraintStructEmbeddedInterface.lib_package.Logger))]
[assembly: GoImplement(typeof(g1<>), typeof(go.ConstraintStructEmbeddedInterface.lib_package.Logger), Promoted = true)]
[assembly: GoImplement(typeof(g2<>), typeof(go.ConstraintStructEmbeddedInterface.lib_package.Logger))]
[assembly: GoImplement(typeof(g2<>), typeof(go.ConstraintStructEmbeddedInterface.lib_package.Logger), Promoted = true)]
[assembly: GoImplement(typeof(gen<>), typeof(go.ConstraintStructEmbeddedInterface.lib_package.Namer), ConstraintProxy = true)]
[assembly: GoImplement(typeof(gen<>), typeof(go.ConstraintStructEmbeddedInterface.lib_package.Setter), ConstraintProxy = true)]
[assembly: GoImplement(typeof(gen<>), typeof(go.ConstraintStructEmbeddedInterface.lib_package.Setter), Promoted = true)]
[assembly: GoImplement(typeof(go.ConstraintStructEmbeddedInterface.lib_package.Box<>), typeof(go.ConstraintStructEmbeddedInterface.lib_package.Namer), ConstraintProxy = true)]
[assembly: GoImplement(typeof(go.ConstraintStructEmbeddedInterface.lib_package.Box<>), typeof(go.ConstraintStructEmbeddedInterface.lib_package.Setter), ConstraintProxy = true)]
[assembly: GoImplement<@in, go.ConstraintStructEmbeddedInterface.lib_package.Logger>(Promoted = true)]
[assembly: GoImplement<@in, go.ConstraintStructEmbeddedInterface.lib_package.Logger>]
[assembly: GoImplement<@is, @lock>(ConstraintProxy = true)]
[assembly: GoImplement<@is, go.ConstraintStructEmbeddedInterface.lib_package.Logger>(Promoted = true)]
[assembly: GoImplement<@is, go.ConstraintStructEmbeddedInterface.lib_package.Logger>]
[assembly: GoImplement<@is, go.ConstraintStructEmbeddedInterface.lib_package.Namer>(ConstraintProxy = true)]
[assembly: GoImplement<@out, @lock>(ConstraintProxy = true)]
[assembly: GoImplement<@out, go.ConstraintStructEmbeddedInterface.lib_package.Logger>(Promoted = true)]
[assembly: GoImplement<@out, go.ConstraintStructEmbeddedInterface.lib_package.Logger>]
[assembly: GoImplement<@params, go.ConstraintStructEmbeddedInterface.lib_package.Logger>(Promoted = true)]
[assembly: GoImplement<@params, go.ConstraintStructEmbeddedInterface.lib_package.Logger>]
[assembly: GoImplement<@params, go.ConstraintStructEmbeddedInterface.lib_package.Namer>(ConstraintProxy = true)]
[assembly: GoImplement<Namer, go.ConstraintStructEmbeddedInterface.lib_package.Namer>(Promoted = true)]
[assembly: GoImplement<Namer, go.ConstraintStructEmbeddedInterface.lib_package.Namer>]
[assembly: GoImplement<a1, go.ConstraintStructEmbeddedInterface.lib_package.Logger>(Promoted = true)]
[assembly: GoImplement<a1, go.ConstraintStructEmbeddedInterface.lib_package.Logger>]
[assembly: GoImplement<a2, go.ConstraintStructEmbeddedInterface.lib_package.Logger>(Promoted = true)]
[assembly: GoImplement<a2, go.ConstraintStructEmbeddedInterface.lib_package.Logger>]
[assembly: GoImplement<a3, go.ConstraintStructEmbeddedInterface.lib_package.Logger>(Promoted = true)]
[assembly: GoImplement<a3, go.ConstraintStructEmbeddedInterface.lib_package.Logger>]
[assembly: GoImplement<a4, go.ConstraintStructEmbeddedInterface.lib_package.Logger>(Promoted = true)]
[assembly: GoImplement<a4, go.ConstraintStructEmbeddedInterface.lib_package.Logger>]
[assembly: GoImplement<a5, go.ConstraintStructEmbeddedInterface.lib_package.Logger>(Promoted = true)]
[assembly: GoImplement<a5, go.ConstraintStructEmbeddedInterface.lib_package.Logger>]
[assembly: GoImplement<a6, go.ConstraintStructEmbeddedInterface.lib_package.Namer>]
[assembly: GoImplement<a8, go.ConstraintStructEmbeddedInterface.lib_package.Logger>]
[assembly: GoImplement<bytes_package.Buffer, io_package.ReadWriter>(Pointer = true)]
[assembly: GoImplement<deep, go.ConstraintStructEmbeddedInterface.lib_package.Namer>(ConstraintProxy = true)]
[assembly: GoImplement<deep, go.ConstraintStructEmbeddedInterface.lib_package.Setter>(ConstraintProxy = true)]
[assembly: GoImplement<deep, go.ConstraintStructEmbeddedInterface.lib_package.Setter>(Promoted = true)]
[assembly: GoImplement<deepPtr, go.ConstraintStructEmbeddedInterface.lib_package.Namer>(ConstraintProxy = true)]
[assembly: GoImplement<deepPtr, go.ConstraintStructEmbeddedInterface.lib_package.Setter>(ConstraintProxy = true)]
[assembly: GoImplement<deepPtr, go.ConstraintStructEmbeddedInterface.lib_package.Setter>(Promoted = true)]
[assembly: GoImplement<embI, go.ConstraintStructEmbeddedInterface.lib_package.Namer>(ConstraintProxy = true)]
[assembly: GoImplement<embI, go.ConstraintStructEmbeddedInterface.lib_package.Namer>(Promoted = true)]
[assembly: GoImplement<embS, go.ConstraintStructEmbeddedInterface.lib_package.Namer>(ConstraintProxy = true)]
[assembly: GoImplement<embS, go.ConstraintStructEmbeddedInterface.lib_package.Setter>(ConstraintProxy = true)]
[assembly: GoImplement<embS, go.ConstraintStructEmbeddedInterface.lib_package.Setter>(Promoted = true)]
[assembly: GoImplement<g2<nint>, go.ConstraintStructEmbeddedInterface.lib_package.Namer>]
[assembly: GoImplement<go.ConstraintStructEmbeddedInterface.lib_package.Deep, go.ConstraintStructEmbeddedInterface.lib_package.Namer>(ConstraintProxy = true)]
[assembly: GoImplement<go.ConstraintStructEmbeddedInterface.lib_package.Log, @lock>(ConstraintProxy = true)]
[assembly: GoImplement<go.ConstraintStructEmbeddedInterface.lib_package.Log, go.ConstraintStructEmbeddedInterface.lib_package.hidden>(Pointer = true)]
[assembly: GoImplement<go.ConstraintStructEmbeddedInterface.lib_package.Logged, go.ConstraintStructEmbeddedInterface.lib_package.Namer>]
[assembly: GoImplement<go.ConstraintStructEmbeddedInterface.lib_package.Named, go.ConstraintStructEmbeddedInterface.lib_package.Namer>(ConstraintProxy = true)]
[assembly: GoImplement<go.ConstraintStructEmbeddedInterface.lib_package.Ptr, go.ConstraintStructEmbeddedInterface.lib_package.Namer>(ConstraintProxy = true)]
[assembly: GoImplement<kv, go.ConstraintStructEmbeddedInterface.lib_package.Pair<nint>>(Pointer = true)]
[assembly: GoImplement<over, go.ConstraintStructEmbeddedInterface.lib_package.Namer>(ConstraintProxy = true)]
[assembly: GoImplement<over, go.ConstraintStructEmbeddedInterface.lib_package.Setter>(ConstraintProxy = true)]
[assembly: GoImplement<over, go.ConstraintStructEmbeddedInterface.lib_package.Setter>(Pointer = true)]
[assembly: GoImplement<own, go.ConstraintStructEmbeddedInterface.lib_package.Logger>(Pointer = true)]
[assembly: GoImplement<p1, go.ConstraintStructEmbeddedInterface.lib_package.Pair<nint>>(Promoted = true)]
[assembly: GoImplement<p1, go.ConstraintStructEmbeddedInterface.lib_package.Pair<nint>>]
[assembly: GoImplement<p2<nint>, go.ConstraintStructEmbeddedInterface.lib_package.Pair<nint>>]
[assembly: GoImplement<rd, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<rd, io_package.Reader>]
[assembly: GoImplement<rw, io_package.ReadWriter>(Promoted = true)]
[assembly: GoImplement<rw, io_package.Reader>]
[assembly: GoImplement<str, fmt_package.Stringer>]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<two, fmt_package.Stringer>(Promoted = true)]
[assembly: GoImplement<two, go.ConstraintStructEmbeddedInterface.lib_package.Namer>(ConstraintProxy = true)]
[assembly: GoImplement<two, go.ConstraintStructEmbeddedInterface.lib_package.Namer>(Promoted = true)]
[assembly: GoImplement<two, go.fmt_package.Stringer>(ConstraintProxy = true)]
[assembly: GoImplement<viaAlias, alias>(Promoted = true)]
[assembly: GoImplement<viaAlias, go.ConstraintStructEmbeddedInterface.lib_package.Logger>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(a7))]
[assembly: GoFieldAccess(typeof(embI))]
[assembly: GoFieldAccess(typeof(go.ConstraintStructEmbeddedInterface.lib_package.Item))]
[assembly: GoFieldAccess(typeof(over))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ACM6gIAADhyUkJTAgKSQlJTAgKSCgoKmpoKCgoKCgoKCgoKCgoKCgoKCgoKCgg==", "56-60:1;82-82:1;83-83:2", "", "", "", "84:39,85:9")]
[assembly: GoPositionMap("pairs.go", "pairs.cs", "AAsWwoIACAqiooKCggAJDNKilAAkNJCUgoKSgoKCgpSSgoKCgoKClJKCgpSSgoKCgoKClIKUgJKAkoA=", "62-62:1;63-69:2;70-78:3;79-83:4;84-92:5;93-95:6;96-96:7;97-97:8;98-98:9")]
[assembly: GoPositionMap("witness.go", "witness.cs", "AA0W0oKUpqKigoKCgrjSopSmwqKCgpTqkoCAgABnUAARCIKCgqaCmIKCgoCAkpCAkpCAkpCAkpCAkpCSkpSQgJKQkoCSgJKClICSkICSgJKAkoCSgg==", "92-96:1;103-103:1;105-105:2;106-106:3;107-107:4;108-108:5;109-109:6;110-110:7;111-113:8;114-114:9;115-115:10;116-116:11;117-117:12;118-120:13;121-121:14;122-122:15;123-123:16;124-124:17;125-125:18", "", "", "", "201:43,202:9")]
// </GoSourcePositionMaps>

namespace go;

using go.ConstraintStructEmbeddedInterface;
using static go.main_package;
using lib = go.ConstraintStructEmbeddedInterface.lib_package;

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
    internal partial interface @lock {}
    internal partial struct @in {}
    internal partial struct @is {}
    internal partial struct @out {}
    internal partial struct @params {}
    internal partial struct a1 {}
    internal partial struct a2 {}
    internal partial struct a3 {}
    internal partial struct a4 {}
    internal partial struct a5 {}
    internal partial struct a6 {}
    internal partial struct a7 {}
    internal partial struct a8 {}
    internal partial struct deep {}
    internal partial struct deepPtr {}
    internal partial struct embI {}
    internal partial struct embS {}
    [GoValueClone("v")] internal partial struct g1<T> {}
    [GoValueClone("g1", "w")] internal partial struct g2<T> {}
    [GoValueClone("v")] internal partial struct gen<T> {}
    internal partial struct hid {}
    [GoTypeArgs("A", "T")] internal partial struct keyed<A, T, TΔPair> {}
    internal partial struct kv {}
    internal partial struct nested {}
    internal partial struct over {}
    internal partial struct own {}
    internal partial struct p1 {}
    internal partial struct p2<A> {}
    internal partial struct rd {}
    internal partial struct rw {}
    [GoTypeArgs("T")] internal partial struct shelf<T, TΔLogger> {}
    internal partial struct str {}
    internal partial struct two {}
    internal partial struct viaAlias {}
    public partial struct Namer {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgo2csꓸConstraintStructEmbeddedInterfaceꓸlib() => builtin.initPackage(typeof(ConstraintStructEmbeddedInterface.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal readonly partial struct @isжlibꓸLoggerΔshape : libꓸLoggerΔshape<ж<@is>> { public static @string Logf(ж<@is> self, @string f, params global::go.variadic<any> a) => self.Value.@in.Logged.Logger.Logf(f, a); public static (nint, error) Move(ж<@is> self, nint dx, nint dy, ж<slice<nint>> into) => self.Value.@in.Logged.Logger.Move(dx, dy, into); public static @string Name(ж<@is> self) => self.Value.@in.Logged.Logger.Name(); public static void Reset(ж<@is> self) => self.Value.@in.Logged.Logger.Reset(); }
    internal readonly partial struct @paramsжlibꓸLoggerΔshape : libꓸLoggerΔshape<ж<@params>> { public static @string Logf(ж<@params> self, @string f, params global::go.variadic<any> a) => self.Value.@out.Value.Logger.Logf(f, a); public static (nint, error) Move(ж<@params> self, nint dx, nint dy, ж<slice<nint>> into) => self.Value.@out.Value.Logger.Move(dx, dy, into); public static @string Name(ж<@params> self) => self.Value.@out.Value.Logger.Name(); public static void Reset(ж<@params> self) => self.Value.@out.Value.Logger.Reset(); }
    internal readonly partial struct a1жlibꓸLoggerΔshape : libꓸLoggerΔshape<ж<a1>> { public static @string Logf(ж<a1> self, @string f, params global::go.variadic<any> a) => self.Value.Logger.Logf(f, a); public static (nint, error) Move(ж<a1> self, nint dx, nint dy, ж<slice<nint>> into) => self.Value.Logger.Move(dx, dy, into); public static @string Name(ж<a1> self) => self.Value.Logger.Name(); public static void Reset(ж<a1> self) => self.Value.Logger.Reset(); }
    internal readonly partial struct a2жlibꓸLoggerΔshape : libꓸLoggerΔshape<ж<a2>> { public static @string Logf(ж<a2> self, @string f, params global::go.variadic<any> a) => self.Value.a1.Logger.Logf(f, a); public static (nint, error) Move(ж<a2> self, nint dx, nint dy, ж<slice<nint>> into) => self.Value.a1.Logger.Move(dx, dy, into); public static @string Name(ж<a2> self) => self.Value.a1.Logger.Name(); public static void Reset(ж<a2> self) => self.Value.a1.Logger.Reset(); }
    internal readonly partial struct a3жlibꓸLoggerΔshape : libꓸLoggerΔshape<ж<a3>> { public static @string Logf(ж<a3> self, @string f, params global::go.variadic<any> a) => self.Value.a2.Value.a1.Logger.Logf(f, a); public static (nint, error) Move(ж<a3> self, nint dx, nint dy, ж<slice<nint>> into) => self.Value.a2.Value.a1.Logger.Move(dx, dy, into); public static @string Name(ж<a3> self) => self.Value.a2.Value.a1.Logger.Name(); public static void Reset(ж<a3> self) => self.Value.a2.Value.a1.Logger.Reset(); }
    internal readonly partial struct a4жlibꓸLoggerΔshape : libꓸLoggerΔshape<ж<a4>> { public static @string Logf(ж<a4> self, @string f, params global::go.variadic<any> a) => self.Value.Logged.Logger.Logf(f, a); public static (nint, error) Move(ж<a4> self, nint dx, nint dy, ж<slice<nint>> into) => self.Value.Logged.Logger.Move(dx, dy, into); public static @string Name(ж<a4> self) => self.Value.Logged.Logger.Name(); public static void Reset(ж<a4> self) => self.Value.Logged.Logger.Reset(); }
    internal readonly partial struct a5жlibꓸLoggerΔshape : libꓸLoggerΔshape<ж<a5>> { public static @string Logf(ж<a5> self, @string f, params global::go.variadic<any> a) => self.Value.Logged.Value.Logger.Logf(f, a); public static (nint, error) Move(ж<a5> self, nint dx, nint dy, ж<slice<nint>> into) => self.Value.Logged.Value.Logger.Move(dx, dy, into); public static @string Name(ж<a5> self) => self.Value.Logged.Value.Logger.Name(); public static void Reset(ж<a5> self) => self.Value.Logged.Value.Logger.Reset(); }
    internal readonly partial struct g1жlibꓸLoggerΔshape<T> : libꓸLoggerΔshape<ж<g1<T>>> { public static @string Logf(ж<g1<T>> self, @string f, params global::go.variadic<any> a) => self.Value.Logger.Logf(f, a); public static (nint, error) Move(ж<g1<T>> self, nint dx, nint dy, ж<slice<nint>> into) => self.Value.Logger.Move(dx, dy, into); public static @string Name(ж<g1<T>> self) => self.Value.Logger.Name(); public static void Reset(ж<g1<T>> self) => self.Value.Logger.Reset(); }
    internal readonly partial struct g2жlibꓸLoggerΔshape<T> : libꓸLoggerΔshape<ж<g2<T>>> { public static @string Logf(ж<g2<T>> self, @string f, params global::go.variadic<any> a) => self.Value.g1.Logger.Logf(f, a); public static (nint, error) Move(ж<g2<T>> self, nint dx, nint dy, ж<slice<nint>> into) => self.Value.g1.Logger.Move(dx, dy, into); public static @string Name(ж<g2<T>> self) => self.Value.g1.Logger.Name(); public static void Reset(ж<g2<T>> self) => self.Value.g1.Logger.Reset(); }
    internal readonly partial struct nestedжlibꓸLoggerΔshape : libꓸLoggerΔshape<ж<nested>> { public static @string Logf(ж<nested> self, @string f, params global::go.variadic<any> a) => self.Value.own.Logger.Logf(f, a); public static (nint, error) Move(ж<nested> self, nint dx, nint dy, ж<slice<nint>> into) => self.Value.own.Logger.Move(dx, dy, into); public static @string Name(ж<nested> self) => self.Name(); public static void Reset(ж<nested> self) => self.Value.own.Logger.Reset(); }
    internal readonly partial struct ownжlibꓸLoggerΔshape : libꓸLoggerΔshape<ж<own>> { public static @string Logf(ж<own> self, @string f, params global::go.variadic<any> a) => self.Value.Logger.Logf(f, a); public static (nint, error) Move(ж<own> self, nint dx, nint dy, ж<slice<nint>> into) => self.Value.Logger.Move(dx, dy, into); public static @string Name(ж<own> self) => self.Name(); public static void Reset(ж<own> self) => self.Value.Logger.Reset(); }
    internal readonly partial struct p1жlibꓸPairΔshape : libꓸPairΔshape<ж<p1>, nint> { public static nint Key(ж<p1> self) => self.Value.Pair.Key(); public static nint Put(ж<p1> self, nint p0) => self.Value.Pair.Put(p0); }
    internal readonly partial struct p2жlibꓸPairΔshape<A> : libꓸPairΔshape<ж<p2<A>>, A> { public static A Key(ж<p2<A>> self) => self.Value.Pair.Key(); public static A Put(ж<p2<A>> self, A p0) => self.Value.Pair.Put(p0); }
    internal readonly partial struct rdжioꓸReaderΔshape : ioꓸReaderΔshape<ж<rd>> { public static (nint, error) Read(ж<rd> self, slice<byte> p) => self.Value.Reader.Read(p); }
    internal readonly partial struct rwжioꓸReaderΔshape : ioꓸReaderΔshape<ж<rw>> { public static (nint, error) Read(ж<rw> self, slice<byte> p) => self.Value.ReadWriter.Read(p); }
    internal readonly partial struct viaAliasжlibꓸLoggerΔshape : libꓸLoggerΔshape<ж<viaAlias>> { public static @string Logf(ж<viaAlias> self, @string f, params global::go.variadic<any> a) => self.Value.alias.Logf(f, a); public static (nint, error) Move(ж<viaAlias> self, nint dx, nint dy, ж<slice<nint>> into) => self.Value.alias.Move(dx, dy, into); public static @string Name(ж<viaAlias> self) => self.Value.alias.Name(); public static void Reset(ж<viaAlias> self) => self.Value.alias.Reset(); }
    public interface ioꓸReaderΔshape<T> { static abstract (nint, error) Read(T self, slice<byte> p); }
    public interface libꓸLoggerΔshape<T> { static abstract @string Logf(T self, @string f, params global::go.variadic<any> a); static abstract (nint, error) Move(T self, nint dx, nint dy, ж<slice<nint>> into); static abstract @string Name(T self); static abstract void Reset(T self); }
    public interface libꓸPairΔshape<T, A> { static abstract A Key(T self); static abstract A Put(T self, A p0); }
    public readonly partial struct ioꓸReaderΔshapeOf<T> : ioꓸReaderΔshape<T> where T : io_package.Reader { public static (nint, error) Read(T self, slice<byte> p) => self.Read(p); }
    public readonly partial struct libꓸLoggedжlibꓸLoggerΔshape : libꓸLoggerΔshape<ж<global::go.ConstraintStructEmbeddedInterface.lib_package.Logged>> { public static @string Logf(ж<global::go.ConstraintStructEmbeddedInterface.lib_package.Logged> self, @string f, params global::go.variadic<any> a) => self.Value.Logger.Logf(f, a); public static (nint, error) Move(ж<global::go.ConstraintStructEmbeddedInterface.lib_package.Logged> self, nint dx, nint dy, ж<slice<nint>> into) => self.Value.Logger.Move(dx, dy, into); public static @string Name(ж<global::go.ConstraintStructEmbeddedInterface.lib_package.Logged> self) => self.Value.Logger.Name(); public static void Reset(ж<global::go.ConstraintStructEmbeddedInterface.lib_package.Logged> self) => self.Value.Logger.Reset(); }
    public readonly partial struct libꓸLoggerΔshapeOf<T> : libꓸLoggerΔshape<T> where T : ConstraintStructEmbeddedInterface.lib_package.Logger { public static @string Logf(T self, @string f, params global::go.variadic<any> a) => self.Logf(f, a); public static (nint, error) Move(T self, nint dx, nint dy, ж<slice<nint>> into) => self.Move(dx, dy, into); public static @string Name(T self) => self.Name(); public static void Reset(T self) => self.Reset(); }
    public readonly partial struct libꓸPairΔshapeOf<T, A> : libꓸPairΔshape<T, A> where T : ConstraintStructEmbeddedInterface.lib_package.Pair<A> { public static A Key(T self) => self.Key(); public static A Put(T self, A p0) => self.Put(p0); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.keyed<,,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛkeyed;
[GoMethodHost(typeof(main_package.shelf<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛshelf;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛkeyed {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static slice<A> /*r*/ swap<A, T, TΔPair>(this ref keyed<A, T, TΔPair> k, A a) where TΔPair : struct, libꓸPairΔshape<T, A> => main_package.swap⁔<A, T, TΔPair>(ref k, a);
}
partial class mainᴛshelf {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void print<T, TΔLogger>(this ref shelf<T, TΔLogger> s) where TΔLogger : struct, libꓸLoggerΔshape<T> => main_package.print⁔<T, TΔLogger>(ref s);
}
// </MethodForwarders>
