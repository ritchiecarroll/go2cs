// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static go.index.suffixarray_package;
using static go.index.suffixarray_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<index, sort_package.Interface>(Pointer = true)]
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
[assembly: GoPositionMap("index/suffixarray/suffixarray_test.go", "suffixarray_test.cs", "AB42AFWuAbKClIKCgpSCpraigqaCAAgSgoKCgoKUgriUgoKC3KKCpoIACBKCgoKCuJSCgoLuooKCggAHEIKCgoKUuIK2ooK4soKUgpSCgoKmqMKCgIKkgoKAgqSCpoKCpoKCgIKkgriCgoCCpIKmpoKygoKCgoKCgriCpoKCgpSClIKCgoKCgpS4goKCgoKClAANDKK4goKUgoKUpgALGIKCgoKClIKCgoKClLiCpqaCgoKClIK4poKCgoKUgs7CgoKUpoKCgoLOopKCgqaCgoKUgoKClIKCuKiCnNKCgoKCgoKCuIKCgviCgpSCgoLGgoKCgpSUlILGtIKCxqaCgpSUgriCgoKCgpSClIKClIKCgpSSgoKUkoKkgoKClAAHEIKCgoKkgoKUkoKkgoKCgoKCgoKCgIKkgoCCtg==", "267-269:1;312-314:1;319-327:1;331-339:1;345-358:1;360-392:2;394-406:3;408-420:4;445-450:1;507-516:1;537-539:1;544-579:1;561-577:1.1;566-575:1.1.1;593-614:1", "", "", "", "293:51,294:9,345:47,346:9,491:42,492:9")]
// </GoSourcePositionMaps>

namespace go.index;

using static go.index.suffixarray_package;
using static go.index.suffixarray_internal_test_package;

[GoPackage("suffixarray")]
public static partial class suffixarray_internal_test_package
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
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(go.io.fs_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(go.math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(suffixarray_internal_test_package.index)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class suffixarray_internal_testᴛindex;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class suffixarray_internal_testᴛindex {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this ref index x) => suffixarray_internal_test_package.Len⁔(ref x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Less(this ref index x, nint i, nint j) => suffixarray_internal_test_package.Less⁔(ref x, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Swap(this ref index x, nint i, nint j) => suffixarray_internal_test_package.Swap⁔(ref x, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<byte> at(this ref index x, nint i) => suffixarray_internal_test_package.at⁔(ref x, i);
}
// </MethodForwarders>
