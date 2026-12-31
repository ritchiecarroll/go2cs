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
using static go.InlineArrayWholeUses.sockaddr_package;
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
// </InterfaceImplementations>

// The struct types whose arrays this package holds inline (the go.arrays family), as the converter
// admitted them: a `GoInlineArrayType` record per named type, a `GoInlineArrayKeys` record with the
// count and a digest of every admitted type (anonymous ones included), a `GoInlineArrayAnonymous`
// record per admitted anonymous type, a `GoInlineArraySeed` record per -inline-arrays seed, and a
// `GoInlineArrays` record naming the rule when it is not the default. A -tests conversion applies the
// same rule and seeds rather than deciding again, and refuses a production set that admits differently.
// The section exists only while there is a record to hold.
// <InlineArrays>
[assembly: go.golib.GoInlineArrayKeys(8, "7bb9b3f19a90e53f")]
[assembly: go.golib.GoInlineArrayType("Luid")]
[assembly: go.golib.GoInlineArrayType("Privileges")]
[assembly: go.golib.GoInlineArrayType("Raw")]
[assembly: go.golib.GoInlineArrayType("RawAny")]
[assembly: go.golib.GoInlineArrayType("RawInet4")]
[assembly: go.golib.GoInlineArrayType("RawService")]
[assembly: go.golib.GoInlineArrayType("RawUnix")]
[assembly: go.golib.GoInlineArrayType("Record")]
[assembly: go.golib.GoInlineArrays("wide")]
// </InlineArrays>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Inet4))]
[assembly: GoFieldAccess(typeof(Privileges))]
[assembly: GoFieldAccess(typeof(RawInet4))]
[assembly: GoFieldAccess(typeof(RawService))]
[assembly: GoFieldAccess(typeof(RawUnix))]
[assembly: GoFieldAccess(typeof(Record))]
[assembly: GoFieldAccess(typeof(Request))]
[assembly: GoFieldAccess(typeof(Service))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("sockaddr.go", "sockaddr.cs", "AD1+ooKClMyigpSmgoKUpoKClqKCgoKClKiCqKKUgoKCgpSklIKmlIKmpJSmAA0coqaCAAgUgqagopKggKKCgoKUsqaipoKoooKowoKk")]
// </GoSourcePositionMaps>

namespace go.InlineArrayWholeUses;

using static go.InlineArrayWholeUses.sockaddr_package;

[GoPackage("sockaddr", ImportPath = "go2cs/InlineArrayWholeUses/sockaddr")]
public static partial class sockaddr_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoBoxViews] [GoValueClone("Addr")] public partial struct Inet4 {}
    public partial struct Luid {}
    [GoBoxViews] public partial struct Privileges {}
    public partial struct Raw {}
    public partial struct RawAny {}
    [GoBoxViews] public partial struct RawInet4 {}
    [GoBoxViews] public partial struct RawService {}
    [GoBoxViews] public partial struct RawUnix {}
    [GoBoxViews] public partial struct Record {}
    [GoBoxViews] public partial struct Request {}
    [GoBoxViews] public partial struct Service {}
    public partial struct Unix {}
    public partial struct label {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(sockaddr_package.Inet4)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sockaddrᴛInet4;
[GoMethodHost(typeof(sockaddr_package.Privileges)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sockaddrᴛPrivileges;
[GoMethodHost(typeof(sockaddr_package.Record)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sockaddrᴛRecord;
[GoMethodHost(typeof(sockaddr_package.Request)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sockaddrᴛRequest;
[GoMethodHost(typeof(sockaddr_package.Service)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sockaddrᴛService;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class sockaddrᴛInet4 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (unsafe_package.Pointer, uint32) Raw(this ж<Inet4> Ꮡsa) => sockaddr_package.Raw⁔(Ꮡsa);
}
partial class sockaddrᴛPrivileges {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<Luid> All(this ж<Privileges> Ꮡp) => sockaddr_package.All⁔(Ꮡp);
}
partial class sockaddrᴛRecord {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetKey(this ref Record r, /*[4]*/ array<uint32> k) => sockaddr_package.SetKey⁔(ref r, k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static /*[4]*/ array<uint32> GetKey(this ref Record r) => sockaddr_package.GetKey⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Record Renamed(this Record r, /*[8]*/ array<byte> n) => sockaddr_package.Renamed⁔(r, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<uint32> KeyPointer(this ж<Record> Ꮡr) => sockaddr_package.KeyPointer⁔(Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<uint32> KeySlice(this ж<Record> Ꮡr) => sockaddr_package.KeySlice⁔(Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<uint64> NameWord(this ж<Record> Ꮡr) => sockaddr_package.NameWord⁔(Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool SameKey(this ref Record r, Record other) => sockaddr_package.SameKey⁔(ref r, other);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error /*err*/ Fill(this ref Record r) => sockaddr_package.Fill⁔(ref r);
}
partial class sockaddrᴛRequest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<byte> Name(this ж<Request> Ꮡr) => sockaddr_package.Name⁔(Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Clear(this ж<Request> Ꮡr) => sockaddr_package.Clear⁔(Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint32 Word(this ж<Request> Ꮡr) => sockaddr_package.Word⁔(Ꮡr);
}
partial class sockaddrᴛService {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (unsafe_package.Pointer, uint32) Raw(this ж<Service> Ꮡsa) => sockaddr_package.Raw⁔(Ꮡsa);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint, /*[20]*/ array<uint8>) Rename(this ж<Service> Ꮡsa, label l) => sockaddr_package.Rename⁔(Ꮡsa, l);
}
// </MethodForwarders>
