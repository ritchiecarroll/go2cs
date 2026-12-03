// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static go.image.png_package;
using static go.image.png_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b66696c6520737472696e673b2065727220737472696e677d", "readerErrorsᴛ1")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<pool, global::go.image.png_package.EncoderBufferPool>(Pointer = true)]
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
[assembly: GoPositionMap("image/png/fuzz_test.go", "fuzz_test.cs", "ABogooKmgoKUgoKUgoKUpoKCgpSClIKClNyygoKCgoKUgoKClIKCgg==", "36-73:1")]
[assembly: GoPositionMap("image/png/paeth_test.go", "paeth_test.cs", "AA0agoKUqqKCgoKCgoKClKiSgqSCyIKCgoKCgoLuooK4goKCgoKCgoKCgoKClIKCgoKCgoKC")]
[assembly: GoPositionMap("image/png/reader_test.go", "reader_test.cs", "ABQoACVMAAcQ3IKCgpSS3AAQIgANHAAdFpKCgoKClLSkgoKClLS0tKS4goKAgpSUtLS0tMbKgIKUyIKCgoKCgpS0xKSClJSCgpSCgoKCgpSUgoK4lIKCgri0pMaCgoK4tKTsgoKUgoLGgoLGgoLGgoLGgoKUtIKU+oKClLSClPqCgoKCgoKCpoKCgpS2lILUgoKClJSCgoKmpoKClKaCgoK2goKClJKmgoKCgpSCgpSCAAkUgoK4goKmgpSCptQABhSCgoKCgpSClILKgoKCgoKUkoKCgpSCgoKUgoKm9IKCgpSCgpSCABIIiNqCggAaCIbcgoKqtIKClIIAFwgAABoAEA6CgoKCgoKUgpSCgpSCgpS0goKUtIKUpILKgsqCgviUgoKCuIKCAAsIlAAOHoKmgoKCgoKCzN6mAAEaggANCIKClABCkAGCgoKCgoKUgoKCgoKCgoKCptyC7riCuIK4AAoWABo2goKCgqaCgoKCuKKCgpSCgpSCgoKC+ILmguaC5oLmguaC", "", "", "", "79:17,149:17,440:21,449:21,529:21")]
[assembly: GoPositionMap("image/png/writer_test.go", "writer_test.cs", "ABUmgoKClIKCgoKCgoKCgrimgoKCgpSmgoKCgqaUgoKUgpSCgoKmgoKClIKCgqaCgoIACgqCpAAfSrKkgoLulIKCgoK6koCCgqSCgpSCgpSUgoLYgoKClIKClILIAAoOgpSSgIKkgoCCtoKUgIKkgILIgoKCgqaCgoKClIKCggAICIKSgoKCgoKCgoKCgoLKAAYUspKCgoKUgoLcooKCgoKCAAcQgqaipqKCpoKCgoLoopSCgoKmgpSCgoKC6KKCgpSCgoKCuKKYgoKCgriilIKCgqaClIKCgoK4opKCgoKClLS0yIKUgoKCgg==", "131-190:1;267-277:1")]
// </GoSourcePositionMaps>

namespace go.image;

using static go.image.png_package;
using static go.image.png_internal_test_package;

[GoPackage("png")]
public static partial class png_internal_test_package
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
    [GoInit] internal static void initᴛᴛimportꓸcompressꓸzlib() => builtin.initPackage(typeof(compress.zlib_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbase64() => builtin.initPackage(typeof(encoding.base64_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbinary() => builtin.initPackage(typeof(encoding.binary_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸimage() => builtin.initPackage(typeof(image_package));
    [GoInit] internal static void initᴛᴛimportꓸimageꓸcolor() => builtin.initPackage(typeof(go.image.color_package));
    [GoInit] internal static void initᴛᴛimportꓸimageꓸdraw() => builtin.initPackage(typeof(go.image.draw_package));
    [GoInit] internal static void initᴛᴛimportꓸimageꓸpng() => builtin.initPackage(typeof(go.image.png_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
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
[GoMethodHost(typeof(png_internal_test_package.pool)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class png_internal_testᴛpool;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class png_internal_testᴛpool {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<global::go.image.png_package.EncoderBuffer> Get(this ref pool p) => png_internal_test_package.Get⁔(ref p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Put(this ref pool p, ж<global::go.image.png_package.EncoderBuffer> Ꮡb) => png_internal_test_package.Put⁔(ref p, Ꮡb);
}
// </MethodForwarders>
