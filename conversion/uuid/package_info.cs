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
global using driverꓸValue = object;
using driver = go.database.sql.driver_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.google.uuid_package;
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
[assembly: GoImplement<invalidLengthError, error>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(NullUUID))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/google/uuid@v1.6.0/dce.go", "dce.cs", "ABNAgoKCgoKUroKugqqiqqKmgpSkpKQ=")]
[assembly: GoPositionMap("github.com/google/uuid@v1.6.0/hash.go", "hash.cs", "AA8e0tLS2AAFFqKCgoKCgoKCgq6irqI=")]
[assembly: GoPositionMap("github.com/google/uuid@v1.6.0/marshal.go", "marshal.cs", "AAoUooKCqIKCgpSCqKKogoKUgg==")]
[assembly: GoPositionMap("github.com/google/uuid@v1.6.0/node.go", "node.cs", "ABAqgoKCAAISgoKCpoKCgoKCrIKCgpSqgoKCgpSCrIKClIKCgoKqooKC")]
[assembly: GoPositionMap("github.com/google/uuid@v1.6.0/node_net.go", "node_net.cs", "AAwmgoKCgoKmgoKm")]
[assembly: GoPositionMap("github.com/google/uuid@v1.6.0/null.go", "null.cs", "AA8cAAYqgoKipoKCgqaCqKKClqiigqaogoKUgoKoooKmqIKCgoKUgoKoooKmqKKCgpSCgg==")]
[assembly: GoPositionMap("github.com/google/uuid@v1.6.0/sql.go", "sql.cs", "AAwegpSogqiCgqa4gqqClMamrKI=")]
[assembly: GoPositionMap("github.com/google/uuid@v1.6.0/time.go", "time.cs", "ABk8mrKCgoKsgoKCpoKWgpSYgpSCAAIUgoKCpoKClKqCgoKClIKCgoKUgoKCvKKClIK0grSCgoK0qqI=")]
[assembly: GoPositionMap("github.com/google/uuid@v1.6.0/util.go", "util.cs", "AAoYgoK6ABIogoKC")]
[assembly: GoPositionMap("github.com/google/uuid@v1.6.0/uuid.go", "uuid.cs", "ACJQAAoSgqiCggACGIKCzIKUuLiCgoKCpqSogpTugoKUlKiCgsaClLS0goKCgqakqIKU7oKClJSqgoKClKqygqiigpQAAhKCzIKUuIKUuIKCgtqogoKUgoLKqqKCgqqigoKCpqKCgoKCgoKCgqiilKSkpMqipoKClKaClKSkpKSkAAISgoKClAACHIIAAhKCgoKCgryCgqKU")]
[assembly: GoPositionMap("github.com/google/uuid@v1.6.0/version1.go", "version1.cs", "AAsmgoKCgqaCgoKUgoKClIKClIKU")]
[assembly: GoPositionMap("github.com/google/uuid@v1.6.0/version4.go", "version4.cs", "AAoagr6CAAMigoKUqIKCgoKUgoKmgoKCgoKCgpSUgoKUgoI=")]
[assembly: GoPositionMap("github.com/google/uuid@v1.6.0/version6.go", "version6.cs", "AAsqgoKCggACIoKUgpSCgpSClA==")]
[assembly: GoPositionMap("github.com/google/uuid@v1.6.0/version7.go", "version7.cs", "AAsugoKClIKsgoKCpoKsAAAclJSCgoKCgpSCAAYcgoKUgoSCgoKCgpSC")]
// </GoSourcePositionMaps>

namespace go.github.com.google;

using static go.github.com.google.uuid_package;
using driver = go.database.sql.driver_package;

[GoPackage("uuid", ImportPath = "github.com/google/uuid")]
public static partial class uuid_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct invalidLengthError {}
    public partial struct Domain {}
    [GoBoxViews] [GoValueClone("UUID")] public partial struct NullUUID {}
    public partial struct Time {}
    public partial struct UUID {}
    public partial struct UUIDs {}
    public partial struct Variant {}
    public partial struct Version {}
    // </TypeAccessibility>

    // This package initializes from ᴛᴛinit (package_init.cs). A program's entry point runs
    // it before main; with no Go main to do that (a library used from C#, a test host), this runs it.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛpackage() => builtin.initLibrary(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸmd5() => builtin.initPackage(typeof(crypto.md5_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸrand() => builtin.initPackage(typeof(crypto.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸsha1() => builtin.initPackage(typeof(crypto.sha1_package));
    [GoInit] internal static void initᴛᴛimportꓸdatabaseꓸsqlꓸdriver() => builtin.initPackage(typeof(database.sql.driver_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbinary() => builtin.initPackage(typeof(encoding.binary_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸhex() => builtin.initPackage(typeof(encoding.hex_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸhash() => builtin.initPackage(typeof(hash_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(uuid_package.Domain)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class uuidᴛDomain;
[GoMethodHost(typeof(uuid_package.NullUUID)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class uuidᴛNullUUID;
[GoMethodHost(typeof(uuid_package.Time)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class uuidᴛTime;
[GoMethodHost(typeof(uuid_package.UUID)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class uuidᴛUUID;
[GoMethodHost(typeof(uuid_package.UUIDs)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class uuidᴛUUIDs;
[GoMethodHost(typeof(uuid_package.Variant)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class uuidᴛVariant;
[GoMethodHost(typeof(uuid_package.Version)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class uuidᴛVersion;
[GoMethodHost(typeof(uuid_package.invalidLengthError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class uuidᴛinvalidLengthError;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class uuidᴛDomain {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Domain d) => uuid_package.String⁔(d);
}
partial class uuidᴛNullUUID {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Scan(this ref NullUUID nu, any value) => uuid_package.Scan⁔(ref nu, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (driverꓸValue, error) Value(this NullUUID nu) => uuid_package.Value⁔(nu);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) MarshalBinary(this NullUUID nu) => uuid_package.MarshalBinary⁔(nu);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalBinary(this ref NullUUID nu, slice<byte> data) => uuid_package.UnmarshalBinary⁔(ref nu, data);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) MarshalText(this NullUUID nu) => uuid_package.MarshalText⁔(nu);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalText(this ref NullUUID nu, slice<byte> data) => uuid_package.UnmarshalText⁔(ref nu, data);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) MarshalJSON(this NullUUID nu) => uuid_package.MarshalJSON⁔(nu);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalJSON(this ж<NullUUID> Ꮡnu, slice<byte> data) => uuid_package.UnmarshalJSON⁔(Ꮡnu, data);
}
partial class uuidᴛTime {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (int64 sec, int64 nsec) UnixTime(this Time t) => uuid_package.UnixTime⁔(t);
}
partial class uuidᴛUUID {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Domain Domain(this UUID uuid) => uuid_package.Domain⁔(uuid);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint32 ID(this UUID uuid) => uuid_package.ID⁔(uuid);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) MarshalText(this UUID uuid) => uuid_package.MarshalText⁔(uuid);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalText(this ref UUID uuid, slice<byte> data) => uuid_package.UnmarshalText⁔(ref uuid, data);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) MarshalBinary(this UUID uuid) => uuid_package.MarshalBinary⁔(uuid);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalBinary(this ref UUID uuid, slice<byte> data) => uuid_package.UnmarshalBinary⁔(ref uuid, data);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<byte> NodeID(this UUID uuid) => uuid_package.NodeID⁔(uuid);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Scan(this ref UUID uuid, any src) => uuid_package.Scan⁔(ref uuid, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (driverꓸValue, error) Value(this UUID uuid) => uuid_package.Value⁔(uuid);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Time Time(this UUID uuid) => uuid_package.Time⁔(uuid);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint ClockSequence(this UUID uuid) => uuid_package.ClockSequence⁔(uuid);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this UUID uuid) => uuid_package.String⁔(uuid);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string URN(this UUID uuid) => uuid_package.URN⁔(uuid);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Variant Variant(this UUID uuid) => uuid_package.Variant⁔(uuid);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Version Version(this UUID uuid) => uuid_package.Version⁔(uuid);
}
partial class uuidᴛUUIDs {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<@string> Strings(this UUIDs uuids) => uuid_package.Strings⁔(uuids);
}
partial class uuidᴛVariant {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Variant v) => uuid_package.String⁔(v);
}
partial class uuidᴛVersion {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Version v) => uuid_package.String⁔(v);
}
partial class uuidᴛinvalidLengthError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this invalidLengthError err) => uuid_package.Error⁔(err);
}
// </MethodForwarders>
