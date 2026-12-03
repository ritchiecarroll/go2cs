// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static go.compress.gzip_package;
using static go.compress.gzip_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<limitedWriter, io_package.Writer>(Pointer = true)]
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
[assembly: GoPositionMap("compress/gzip/fuzz_test.go", "fuzz_test.cs", "ABoiooKCgoKClIKClKaCgpSCgpSCgriCgoK4poKCgoKmlIKCpoKmgoKClIKClIKUgg==", "56-91:1")]
[assembly: GoPositionMap("compress/gzip/gunzip_test.go", "gunzip_test.cs", "ABw0ANQC5AW4lIKUgoKCgpSSgpSCgoKUgoK4goKCgpSClIKCgpSCgqbU3IKClIKClJKCooKClJSUtOgACASEkqKCppSCgoKCqKSCgoKmgpSCgoKmgrimgoIACAiCABMugoKCgoKUlIKClILcgpSCgoK4goI=", "463-471:1", "", "", "386:21,441:17")]
[assembly: GoPositionMap("compress/gzip/gzip_test.go", "gzip_test.cs", "AA8ikpSCpoKClIKUgoKUgpSCAAsMopSCgoKCgoKUgqaCgpSCgpSClIKUgpSClIKUgvqSgoKCgoKUgqaCgoKUgoIACAyiAAsegpSCgoKCgpSCpoKCgpSCgoKUgoKUgoIACAqClIKCgoKUgoKmgIK2goKmlIKCpoCCtoKCpoCC/JKCgoKCgoKUgoKUgoK4goKCgoKCgoKCgoIABxCCgoKUgqiSlKKCgIK2gu6Agg==", "", "", "299=Now/1/1/3")]
[assembly: GoPositionMap("compress/gzip/issue14937_test.go", "issue14937_test.cs", "ABo0AAwIgpSUgoKUgoKClIKUlIKClJSClIK4goKCgpSSgoKClJKClA==", "40-48:1", "", "", "80:17,87:17")]
// </GoSourcePositionMaps>

namespace go.compress;

using static go.compress.gzip_package;
using static go.compress.gzip_internal_test_package;

[GoPackage("gzip")]
public static partial class gzip_internal_test_package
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
    [GoInit] internal static void initᴛᴛimportꓸbufio() => builtin.initPackage(typeof(bufio_package));
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcompressꓸflate() => builtin.initPackage(typeof(go.compress.flate_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbase64() => builtin.initPackage(typeof(encoding.base64_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(go.io.fs_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(gzip_internal_test_package.limitedWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gzip_internal_testᴛlimitedWriter;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class gzip_internal_testᴛlimitedWriter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Write(this ref limitedWriter l, slice<byte> p) => gzip_internal_test_package.Write⁔(ref l, p);
}
// </MethodForwarders>
