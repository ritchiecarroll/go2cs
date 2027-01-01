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
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static go.golang.org.x.sys.windows.registry_package;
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
[assembly: go.golib.GoInlineArrays("wide")]
// </InlineArrays>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(KeyInfo))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/registry/key.go", "key.cs", "ACOKAYIAAhCCgoKUgoKClK6CgoKCgoKmgoKClKyKgpSGgoKCgoKmgoKCgpSEgoKUgpSUtIKUAAIQooKCgoKClJSClKiCgoKUAAscgoSIgoKogqiCgqaClA==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/registry/syscall.go", "syscall.cs", "ABAogg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/registry/value.go", "value.cs", "ACBSAAEasoKClIKClIKCgpSmooKClIKCgoKClIKUgpQAAxKCgoKUxqSClIIAAhSCgoKmgoKUggAAEoKCgpSCgqamgoKUgqaCpqyCgpSCgpSCgoKClIKUAAMSooKClIKUgpSCgpSClIKCgoKCpgACEKKCgpSUgpSCgqSClIKkAAQSgoKClIKUpoKCgpSClKqiqqKmgoKClIKqgqqCrIKCgoKCppSCgqqCqIKCgpSsgoKClIKCgoKCgqaCgoKClISCgpSClJS0gpQ=")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/registry/zsyscall_windows.go", "zsyscall_windows.cs", "ABA2gpSkqqiChIKCgoKCgoKWosKClKaiAAoCgpSmoqKClKaiooKUpqIADAKClKaiAAgCgpSmosKClKaywoKClA==")]
// </GoSourcePositionMaps>

namespace go.golang.org.x.sys.windows;

using static go.golang.org.x.sys.windows.registry_package;
using time = go.time_package;

[GoPackage("registry", ImportPath = "golang.org/x/sys/windows/registry")]
public static partial class registry_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial struct Key {}
    [GoBoxViews] public partial struct KeyInfo {}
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
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸgolang_orgꓸxꓸsysꓸwindows() => builtin.initPackage(typeof(go.golang.org.x.sys.windows_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸsyscall() => builtin.initPackage(typeof(syscall_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(registry_package.Key)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class registryᴛKey;
[GoMethodHost(typeof(registry_package.KeyInfo)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class registryᴛKeyInfo;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class registryᴛKey {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Close(this Key k) => registry_package.Close⁔(k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<@string>, error) ReadSubKeyNames(this Key k, nint n) => registry_package.ReadSubKeyNames⁔(k, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<KeyInfo>, error) Stat(this Key k) => registry_package.Stat⁔(k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint n, uint32 valtype, error err) GetValue(this Key k, @string name, slice<byte> buf) => registry_package.GetValue⁔(k, name, buf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte> data, uint32 valtype, error err) getValue(this Key k, @string name, slice<byte> buf) => registry_package.getValue⁔(k, name, buf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string val, uint32 valtype, error err) GetStringValue(this Key k, @string name) => registry_package.GetStringValue⁔(k, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) GetMUIStringValue(this Key k, @string name) => registry_package.GetMUIStringValue⁔(k, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<@string> val, uint32 valtype, error err) GetStringsValue(this Key k, @string name) => registry_package.GetStringsValue⁔(k, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (uint64 val, uint32 valtype, error err) GetIntegerValue(this Key k, @string name) => registry_package.GetIntegerValue⁔(k, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte> val, uint32 valtype, error err) GetBinaryValue(this Key k, @string name) => registry_package.GetBinaryValue⁔(k, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error setValue(this Key k, @string name, uint32 valtype, slice<byte> data) => registry_package.setValue⁔(k, name, valtype, data);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetDWordValue(this Key k, @string name, uint32 valueʗp) => registry_package.SetDWordValue⁔(k, name, valueʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetQWordValue(this Key k, @string name, uint64 valueʗp) => registry_package.SetQWordValue⁔(k, name, valueʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error setStringValue(this Key k, @string name, uint32 valtype, @string value) => registry_package.setStringValue⁔(k, name, valtype, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetStringValue(this Key k, @string name, @string value) => registry_package.SetStringValue⁔(k, name, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetExpandStringValue(this Key k, @string name, @string value) => registry_package.SetExpandStringValue⁔(k, name, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetStringsValue(this Key k, @string name, slice<@string> value) => registry_package.SetStringsValue⁔(k, name, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetBinaryValue(this Key k, @string name, slice<byte> value) => registry_package.SetBinaryValue⁔(k, name, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error DeleteValue(this Key k, @string name) => registry_package.DeleteValue⁔(k, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<@string>, error) ReadValueNames(this Key k, nint n) => registry_package.ReadValueNames⁔(k, n);
}
partial class registryᴛKeyInfo {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static time.Time ModTime(this ref KeyInfo ki) => registry_package.ModTime⁔(ref ki);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool modTimeZero(this ref KeyInfo ki) => registry_package.modTimeZero⁔(ref ki);
}
// </MethodForwarders>
