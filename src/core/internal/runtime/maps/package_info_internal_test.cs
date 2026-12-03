// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
using abi = go.@internal.abi_package;
// </ImportedTypeAliases>

using go;
using static go.@internal.runtime.maps_package;
using static go.@internal.runtime.maps_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// <InterfaceImplementations>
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
[assembly: GoPositionMap("internal/runtime/maps/export_test.go", "export_test.cs", "ABAgAAkSgoKCgqaCgqaCgpSokoKClKaCgoKCgpSClAACEPKCpoKCgoKUlIKCgoK4goKUgoKUyqiygqaCgqaCqJKokg==")]
// </GoSourcePositionMaps>

namespace go.@internal.runtime;

using static go.@internal.runtime.maps_package;
using static go.@internal.runtime.maps_internal_test_package;
using abi = go.@internal.abi_package;

[GoPackage("maps")]
public static partial class maps_internal_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbinary() => builtin.initPackage(typeof(encoding.binary_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸabi() => builtin.initPackage(typeof(go.@internal.abi_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸruntimeꓸmaps() => builtin.initPackage(typeof(go.@internal.runtime.maps_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(go.math_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(global::go.@internal.runtime.maps_package.Map)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class maps_internal_testᴛMap;
[GoMethodHost(typeof(global::go.@internal.runtime.maps_package.table)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class maps_internal_testᴛtable;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class maps_internal_testᴛMap {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint TableCount(this ref global::go.@internal.runtime.maps_package.Map m) => maps_internal_test_package.TableCount⁔(ref m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 GroupCount(this ref global::go.@internal.runtime.maps_package.Map m) => maps_internal_test_package.GroupCount⁔(ref m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static unsafe_package.Pointer KeyFromFullGroup(this ref global::go.@internal.runtime.maps_package.Map m, ж<abi.MapType> Ꮡtyp) => maps_internal_test_package.KeyFromFullGroup⁔(ref m, Ꮡtyp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<global::go.@internal.runtime.maps_package.table> TableFor(this ref global::go.@internal.runtime.maps_package.Map m, ж<abi.MapType> Ꮡtyp, unsafe_package.Pointer key) => maps_internal_test_package.TableFor⁔(ref m, Ꮡtyp, key);
}
partial class maps_internal_testᴛtable {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uint64 GrowthLeft(this ref global::go.@internal.runtime.maps_package.table t) => maps_internal_test_package.GrowthLeft⁔(ref t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static unsafe_package.Pointer GroupsStart(this ref global::go.@internal.runtime.maps_package.table t) => maps_internal_test_package.GroupsStart⁔(ref t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uintptr GroupsLength(this ref global::go.@internal.runtime.maps_package.table t) => maps_internal_test_package.GroupsLength⁔(ref t);
}
// </MethodForwarders>
