// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.image.jpeg_package;

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static global::go.image.jpeg_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b66696c656e616d6520737472696e673b207175616c69747920696e743b20746f6c6572616e636520696e7436347d", "testCaseᴛ1")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<bytes_package.Buffer, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<bytes_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<eofReader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<os_package.File, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<strings_package.Builder, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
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
[assembly: GoFieldAccess(typeof(eofReader))]
[assembly: GoFieldAccess(typeof(image_package.Gray))]
[assembly: GoFieldAccess(typeof(image_package.YCbCr))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("image/jpeg/dct_test.go", "dct_test.cs", "ABEggoKCosqCpoIAEAqCgqamgoKCqJKClKaCgoK4goKCgoKUAAcQgoKCgqaSlIKCuIKmgpKCsrKCgoKCgoKUgoKUlKaUggAEHAAOAoKCgoKCpoKmqJKClKiSgpSmACVMgoKClKiClgAlXgALAoKCgoKCgqqmqLKCgoKCgoKCgoKCgsqClJSCpgACGAALAoKCgoKCgqqmqLKCgoKCgoKCgoKCgoLKgpSUgqamgoKCgoKClJSCuA==", "79-85:1;86-86:2;100-126:1", "", "248=bigFloat/1/32/1,bigFloat/2/32/2,bigFloat/3/32/3,bigFloat/4/32/4,bigFloat/5/32/5,bigFloat/6/32/6,bigFloat/7/32/7,bigFloat/8/32/8,bigFloat/9/32/10,bigFloat/10/32/11,bigFloat/11/32/12,bigFloat/12/32/13,bigFloat/13/32/14,bigFloat/14/32/15,bigFloat/15/32/16,bigFloat/16/32/17,bigFloat/17/32/19,bigFloat/18/32/20,bigFloat/19/32/21,bigFloat/20/32/22,bigFloat/21/32/23,bigFloat/22/32/24,bigFloat/23/32/25,bigFloat/24/32/26,bigFloat/25/32/28,bigFloat/26/32/29,bigFloat/27/32/30,bigFloat/28/32/31,bigFloat/29/32/32,bigFloat/30/32/33,bigFloat/31/32/34,bigFloat/32/32/35")]
[assembly: GoPositionMap("image/jpeg/fuzz_test.go", "fuzz_test.cs", "ABogooKmgoKUgoKUgoKUpoKCgpSClIKClKKCgoKCpIKCgqSCgoI=", "36-66:1")]
[assembly: GoPositionMap("image/jpeg/reader_test.go", "reader_test.cs", "ABkysgALGIKCgoKUgoKClIKCpoKCppSCgoKUgoKUgoLGgoKC1oLagoKClJIACBKygoKUgoKCgoK45pSCgqaCgoKCgpSClMySgpSCpoKC7qaCgoKCggAHEqaCgoKCgpSU9oKCgpSCgoKUgoKClIIACwiOAAdEgoKUpIKClACjAQSEAAK8AoKClIK4lIKCgoCCpLiClICSpIK4goKUlIKCprimgoKCgpSCgoKUgoKCyoKCgqaUgoIACQiCgoKCgoKClJQADRyCgpSCgoKCgpSCyqKCgpSCgpSCgoKCuILmgg==", "252-255:1", "", "185=pixString/1/2/1,pixString/2/2/2", "103:17,255:17")]
[assembly: GoPositionMap("image/jpeg/writer_test.go", "writer_test.cs", "ABguAAoWgoKClILuABYygoKCgoKCgoK4goKCgoKCgoKmlAAICAAIGoKCgpSmgoKClJKmgpSCgoKWkoKCgqaCgoKUgoKmgoLOooKClIKClIKClIKUgqaCgryigoKCgoKCgoKCgoKmpoKClIKUgoLcgoKCgoKCuqKCgoK4ooKCgoKCAAcQgoKCgoK4ooKCgoKCgoKSkraCgoKCgg==", "", "", "223=Intn/1/3/1,Intn/2/3/2,Intn/3/3/3;257=Intn/1/3/1,Intn/2/3/2,Intn/3/3/3", "129:17")]
// </GoSourcePositionMaps>

namespace go.image;

using static global::go.image.jpeg_internal_test_package;

[GoPackage("jpeg")]
public static partial class jpeg_internal_test_package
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
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbase64() => builtin.initPackage(typeof(encoding.base64_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸimage() => builtin.initPackage(typeof(image_package));
    [GoInit] internal static void initᴛᴛimportꓸimageꓸcolor() => builtin.initPackage(typeof(go.image.color_package));
    [GoInit] internal static void initᴛᴛimportꓸimageꓸpng() => builtin.initPackage(typeof(go.image.png_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbig() => builtin.initPackage(typeof(go.math.big_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(go.math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸruntimeꓸdebug() => builtin.initPackage(typeof(runtime.debug_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.image.jpeg_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(global::go.image.jpeg_package.block)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jpeg_internal_testᴛblock;
[GoMethodHost(typeof(jpeg_internal_test_package.eofReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class jpeg_internal_testᴛeofReader;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class jpeg_internal_testᴛblock {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref global::go.image.jpeg_package.block b) => jpeg_internal_test_package.String⁔(ref b);
}
partial class jpeg_internal_testᴛeofReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this ref eofReader r, slice<byte> b) => jpeg_internal_test_package.Read⁔(ref r, b);
}
// </MethodForwarders>
