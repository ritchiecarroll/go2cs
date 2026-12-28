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
using static go.TypesOfGenericCode.caches_package;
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
[assembly: GoDynamicTypeLift("7374727563747b43205b5d3c2d6368616e20696e747d", "named_v")]
[assembly: GoDynamicTypeLift("7374727563747b43205b5d6368616e20696e747d", "plain_v")]
[assembly: GoDynamicTypeLift("7374727563747b58205b5d5b5d54797065734f6647656e65726963436f64652f6361636865732e416e797d", "Run_vᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b58205b5d5b5d616e797d", "Run_v")]
[assembly: GoDynamicTypeLift("7374727563747b5820616e797d", "gany_h")]
[assembly: GoTypeAlias("Any", "object")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<bytes_package.Buffer, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<impl, Named>]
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
[assembly: GoPositionMap("caches.go", "caches.cs", "ABQiABAioKKCgpSCgoKUooKClIKC1IKCgoKUgoLmgoKCgoLUgoKCgoKCgoKCgoKClIKCgoKCgoKCgoKCgoKCAAoIgoKCgoKChIKCgoKCgoKCgoKCgoKCgoI=")]
// </GoSourcePositionMaps>

namespace go.TypesOfGenericCode;

using static go.TypesOfGenericCode.caches_package;

[GoPackage("caches")]
public static partial class caches_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct impl {}
    [GoLocalName("Any", Stored = typeof(object))] public partial interface Anyᴅ {}
    public partial interface Named {}
    [GoValueClone("V")] public partial struct Box<T> {}
    [GoMemberRecord("L", GoMemberFact.Descriptor, typeof(slice<Anyᴅ>))] [GoMemberRecord("M", GoMemberFact.Descriptor, typeof(map<@string, Anyᴅ>))] [GoMemberRecord("F", GoMemberFact.Descriptor, typeof(Anyᴅ))] public partial struct NA {}
    public partial struct PA {}
    public partial struct Run_v {}
    [GoMemberRecord("X", GoMemberFact.Descriptor, typeof(slice<slice<Anyᴅ>>))] public partial struct Run_vᴛ1 {}
    public partial struct gany_h {}
    [GoMemberRecord("C", GoMemberFact.Descriptor, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))] public partial struct named_v {}
    public partial struct plain_v {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸgob() => builtin.initPackage(typeof(encoding.gob_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(caches_package.impl)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cachesᴛimpl;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class cachesᴛimpl {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint M(this impl i) => caches_package.M⁔(i);
}
// </MethodForwarders>
