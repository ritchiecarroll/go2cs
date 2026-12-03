// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.image.gif_package;

// <ImportedTypeAliases>
using image = go.image_package;
// </ImportedTypeAliases>

using go;
using static global::go.image.gif_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b66696c656e616d6520737472696e673b20746f6c6572616e636520696e7436347d", "testCaseᴛ1")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<bytes_package.Buffer, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<bytes_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<global::go.image.gif_package.blockReader, io_package.ByteReader>(Pointer = true)]
[assembly: GoImplement<global::go.image.gif_package.blockWriter, global::go.image.gif_package.writer>]
[assembly: GoImplement<image_package.Paletted, go.image.draw_package.Image>(Pointer = true)]
[assembly: GoImplement<image_package.RGBA, go.image.draw_package.Image>(Pointer = true)]
[assembly: GoImplement<offsetImage, image_package.Image>(Promoted = true)]
[assembly: GoImplement<offsetImage, image_package.Image>]
[assembly: GoImplement<os_package.File, io_package.Reader>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// This package's string literals are hoisted to `static readonly` fields (the standard
// library's form, or -hoist-literals), so no converted file passes a bare literal for
// go2cs-gen's literal interceptor to box. The stamp below tells the generator to skip
// the assembly.
[assembly: GoHoistedLiterals]

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(global::go.image.gif_package.GIF))]
[assembly: GoFieldAccess(typeof(global::go.image.gif_package.encoder))]
[assembly: GoFieldAccess(typeof(image_package.Paletted))]
[assembly: GoFieldAccess(typeof(runtime_package.MemStats))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("image/gif/fuzz_test.go", "fuzz_test.cs", "ABogooKmgoKUgoKUgoKUpoKCgpSClIKClKKCgoKUgoKUgoKC", "36-64:1")]
[assembly: GoPositionMap("image/gif/reader_test.go", "reader_test.cs", "AChClpKCgoCCpICCpAAQBojEABM4goKCyoKCgoKUuKa4ppSClIKUgoK4gpQABhKC3IKCgoKClIKCpoKCgpSCgpSUgoKUgoKCyoKUgoKC3AAPIIKCgoKUgviUgpSCgriCgoKmgoKUpoK4gqamgoKClJTmgoKmgqamgoKClKaCgpS4gqaCAAgSpqaCgoKUlAAMBoIAGkSykoKClIKCgpSCgpSClIIACwyCgoKClIKClIL8koKCyoKClIKAgqSCgoKCgIKkgoKU1KKCgpSCgpSCgoKCuIKCgpSCgpSCgg==", "357-377:1", "", "145=Rect/1/1/3")]
[assembly: GoPositionMap("image/gif/writer_test.go", "writer_test.cs", "ABcqgoKClJKCpoKCgpSSpoKCgpSqooKqooKCgoKCgoKCgoKmytQABRKCgoKCgpSCgoKClIKCgpSCgqaCgoLKgoKClIKCgoKUgoKUgpSCvKKCgpSCgqaCgoKmgoKCpqb6gqTKgoKClIKCpu6CgpSCgoKUyqaCgpSCgoKUgoKmgpSClJKmgpSClIKUgpSCpoKCgpSSgpSCgpSCyoKC1IKCgqa4gIK2yoKUgIL4goK4gsqCAAgSgoKCpoLcgu6CuIKCgpSCgoKUgtyCgriCgoKCgpSCgoKUgoKClICCgraSlMqAgqSAgtoACRSCpriCgoKmgtyCkgAPJgAPIIKClIKClIKUgoLKgpKCgoKCgrgADhqCgoIACQyCgoKCyoKUgoKCgIKkgIKkgpSCuKaCAAoWgoKCgIKCpICCAAoUgqaCgoK4goKCgpSCgpSCgrgACRSCgoKClIKCpgAJFIKCuKKCgoK2goKCgriigoKCgoIACBKCgoKC+KKCgpSCgpSCgoKCuKKCgpTKgpSCgoKC", "398-402:1", "", "198=Bounds/1/1/1;335=Rect/1/3/1,NewPaletted/1/3/1,Rect/2/3/2,NewPaletted/2/3/2,Rect/3/3/3,NewPaletted/3/3/3;372=Add/1/1/2;395=Add/1/1/2;456=Rect/1/1/1,NewPaletted/1/1/1;495=Rect/1/4/2,NewPaletted/1/4/2,Rect/2/4/3,NewPaletted/2/4/3,Rect/3/4/4,NewPaletted/3/4/4,Rect/4/4/5,NewPaletted/4/4/5;541=Rect/1/1/2,NewPaletted/1/1/2;606=Rect/1/9/1,Rect/2/9/2,Rect/3/9/3,Rect/4/9/4,Rect/5/9/5,Rect/6/9/6,Rect/7/9/7,Rect/8/9/8,Rect/9/9/9;729=Intn/1/3/1,Intn/2/3/2,Intn/3/3/3", "30:17,41:17")]
// </GoSourcePositionMaps>

namespace go.image;

using static global::go.image.gif_internal_test_package;
using image = go.image_package;

[GoPackage("gif")]
public static partial class gif_internal_test_package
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
    [GoInit] internal static void initᴛᴛimportꓸcompressꓸlzw() => builtin.initPackage(typeof(compress.lzw_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸhex() => builtin.initPackage(typeof(encoding.hex_package));
    [GoInit] internal static void initᴛᴛimportꓸimage() => builtin.initPackage(typeof(image_package));
    [GoInit] internal static void initᴛᴛimportꓸimageꓸcolor() => builtin.initPackage(typeof(go.image.color_package));
    [GoInit] internal static void initᴛᴛimportꓸimageꓸcolorꓸpalette() => builtin.initPackage(typeof(go.image.color.palette_package));
    [GoInit] internal static void initᴛᴛimportꓸimageꓸdraw() => builtin.initPackage(typeof(go.image.draw_package));
    [GoInit] internal static void initᴛᴛimportꓸimageꓸpng() => builtin.initPackage(typeof(go.image.png_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸruntimeꓸdebug() => builtin.initPackage(typeof(go.runtime.debug_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.image.gif_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(gif_internal_test_package.offsetImage)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gif_internal_testᴛoffsetImage;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class gif_internal_testᴛoffsetImage {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static image.Rectangle Bounds(this offsetImage i) => gif_internal_test_package.Bounds⁔(i);
}
// </MethodForwarders>
