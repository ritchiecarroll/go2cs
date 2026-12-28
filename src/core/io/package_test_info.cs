// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.io_package;
global using static global::go.io_internal_test_package;

// <ImportedTypeAliases>
using Δio = go.io_package;
// </ImportedTypeAliases>

using go;
using static global::go.io_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("696e746572666163657b696f2e5772697465723b20666d742e537472696e6765727d", "testMultiWriter_sink")]
[assembly: GoDynamicTypeLift("7374727563747b696f2e5772697465723b20666d742e537472696e6765727d", "TestMultiWriter_sink")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<TestMultiWriter_WriteStringSingleAlloc_simpleWriter, io_package.Writer>(Promoted = true)]
[assembly: GoImplement<TestMultiWriter_WriteStringSingleAlloc_simpleWriter, io_package.Writer>]
[assembly: GoImplement<TestMultiWriter_sink, fmt_package.Stringer>(Promoted = true)]
[assembly: GoImplement<TestMultiWriter_sink, io_package.Writer>(Promoted = true)]
[assembly: GoImplement<TestMultiWriter_sink, testMultiWriter_sink>]
[assembly: GoImplement<TestNopCloserWriterToForwarding_typeᴛ1, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<TestNopCloserWriterToForwarding_typeᴛ1, io_package.Reader>]
[assembly: GoImplement<TestNopCloserWriterToForwarding_typeᴛ1, io_package.WriterTo>(Promoted = true)]
[assembly: GoImplement<TestPipeCloseError_testError1, error>(Promoted = true)]
[assembly: GoImplement<TestPipeCloseError_testError1, error>]
[assembly: GoImplement<TestPipeCloseError_testError2, error>(Promoted = true)]
[assembly: GoImplement<TestPipeCloseError_testError2, error>]
[assembly: GoImplement<byteAndEOFReader, io_package.Reader>]
[assembly: GoImplement<bytes_package.Buffer, fmt_package.Stringer>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.ReadWriter>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, testMultiWriter_sink>(Pointer = true)]
[assembly: GoImplement<bytes_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<bytes_package.Reader, io_package.ReaderAt>(Pointer = true)]
[assembly: GoImplement<dataAndErrorBuffer, io_package.ReadWriter>(Pointer = true)]
[assembly: GoImplement<errWriter, io_package.Writer>]
[assembly: GoImplement<go.io_test_package.Buffer, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<go.io_test_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<io_package.PipeReader, closer>(Pointer = true)]
[assembly: GoImplement<io_package.PipeWriter, closer>(Pointer = true)]
[assembly: GoImplement<largeWriter, io_package.Writer>]
[assembly: GoImplement<noReadFrom, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<os_package.File, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<os_package.File, io_package.WriterAt>(Pointer = true)]
[assembly: GoImplement<readerFunc, io_package.Reader>]
[assembly: GoImplement<strings_package.Builder, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.ReaderAt>(Pointer = true)]
[assembly: GoImplement<wantedAndErrReader, io_package.Reader>]
[assembly: GoImplement<writeStringChecker, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<writeToChecker, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<writerFunc, io_package.Writer>]
[assembly: GoImplement<zeroErrReader, io_package.Reader>]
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
[assembly: GoFieldAccess(typeof(dataAndErrorBuffer))]
[assembly: GoFieldAccess(typeof(writeToChecker))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("io/io_test.go", "io_test.cs", "ACE4koKCgoKC+IKCgoKCgqaCgriCgoKCgoK4goKCgoKCuIKCgoKCgriCgoKCgoIACRSCgqyygoKCgoKCggAHEILuggAIDLKCgoKCuIKCgoKCgriCgoKCgoK4goKCgoKCuKKCgoKUgoK4ooKCgpSCggAHEIIACQqC5riUgoKmgoKmgoKmgoKmgoKmgoK4goIACRSygoKUpoKCgqaCgoKmgoKCgoKUgpSCgpSClIKClIKUgoKUgpSCgoKClIKUgriCgoKCgoKAgqSClIKUgIKkgoKCgoCCABIIgoIADSyCgoKCgIKkgILalIKUgoKCgoLugoKmgoIACAiCAAQQgoKCggAICoKCgoKCgpSCgpSCAAkUguaCgoKCgoCCtoKCgoKAggAOCIIAAxSUgoKCABQKgoKCgpSSppKCgoKC7pKCgoKCAAcQkgAIGoKCgsrUgoKClIKCgoKUpIKUgoKClIKCgpSClKaCgoKUgoKmgoKCAAgKgoKCgoKUtpSCgoKClAANBIKCgpSCgoKClJSUgoKClIKCyoKCxoKSgoKCpriCgpKCgriCooKSgoI=", "515-524:1;527-537:2;540-561:3;569-606:1;582-591:1.1;639-646:1;647-659:2;663-683:3;688-693:4", "", "", "595:17,663:21,714:17,775:21,789:21,802:21")]
[assembly: GoPositionMap("io/multi_test.go", "multi_test.cs", "AB0mgoKCgoKCgoKCgpSCgoKCpoKCpoKmlJKCgoKUkoKCgpSSuILOgoKUgoKClIKUggAICIKUrIL6opKIkpSC/IKCpoLWgoKCgoIADgiIgpSCgpSCpoKmgoKmgu6CqJKCgoKCooKippSCpoKUgsqChoKClIKCgvqSgoKCgoK6koKCgoKCgpSC7oKosoKCgoKU6JKCgoKCooKCuIKmlIIACBKCppSC6JKCgpSCgr6ygoKCguiCgriSgoKCgLaCgIK2gua2gILIgoKUgpS4goCC2oKAgg==", "23-30:1;31-48:2;49-54:3;55-60:4;61-63:5;112-114:1;182-186:1;204-206:1;207-210:2;268-272:1;331-336:1;335-335:1.1", "", "81=NewReader/1/3/1,NewReader/2/3/3,NewReader/3/3/4,MultiReader/1/2/2;383=Invoke/1/1/5")]
[assembly: GoPositionMap("io/pipe_test.go", "pipe_test.cs", "ABMigoKClIKUqJKCgoKCgoKCgpSCgqaCgoKCgoKUgpS6koKCgoKCgoKClIKUgoKmgoKCAAgUkoKCpoKCgoKClIKCgoKCgriCgoKCgoKmgpSUgoKUgpSCggARJIKmAAgSgoKCgpSUgpSmgrKCgoKUlIKCgoKClIKUgpSCzJKCgoKCgoL8krKCgoKUlIKCgoKUgpSClILMkoKCgoKCgriCgpKClIKCpoKCkoKUgoKmgoKSgoKigoKUgoKmgoKCgpSClIKUgpQACQSCiIKAgqSCgIK2goKAgqSCgIIADAiCvIKUgpKCgsqCgoLcgoKCuIKUgoKigoKClLiCgtyCgpSCgoKCyqKCgoKUggAFEIKCyoKC", "267-270:1;278-281:1;292-300:1;351-377:1;355-360:1.1;379-412:2;384-391:2.1;431-433:1", "", "", "304:17")]
// </GoSourcePositionMaps>

namespace go;

using static global::go.io_test_package;
using Δio = go.io_package;

[GoPackage("io_test")]
public static partial class io_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface closer {}
    internal partial interface testMultiWriter_sink {}
    [GoLocalName("simpleWriter")] internal partial struct TestMultiWriter_WriteStringSingleAlloc_simpleWriter {}
    internal partial struct TestMultiWriter_sink {}
    internal partial struct TestNopCloserWriterToForwarding_type {}
    internal partial struct TestNopCloserWriterToForwarding_typeᴛ1 {}
    internal partial struct TestOffsetWriter_Seek_tests {}
    [GoLocalName("testError1")] internal partial struct TestPipeCloseError_testError1 {}
    [GoLocalName("testError2")] internal partial struct TestPipeCloseError_testError2 {}
    internal partial struct TestSectionReader_ReadAt_tests {}
    internal partial struct TestSectionReader_Size_tests {}
    internal partial struct byteAndEOFReader {}
    internal partial struct dataAndErrorBuffer {}
    internal partial struct errWriter {}
    internal partial struct largeWriter {}
    internal partial struct noReadFrom {}
    internal partial struct pipeReturn {}
    internal partial struct pipeTest {}
    internal partial struct wantedAndErrReader {}
    internal partial struct writeStringChecker {}
    internal partial struct writeToChecker {}
    internal partial struct zeroErrReader {}
    public partial struct Buffer {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸsha1() => builtin.initPackage(typeof(crypto.sha1_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(go.sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.io_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(io_test_package.byteAndEOFReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class io_testᴛbyteAndEOFReader;
[GoMethodHost(typeof(io_test_package.dataAndErrorBuffer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class io_testᴛdataAndErrorBuffer;
[GoMethodHost(typeof(io_test_package.errWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class io_testᴛerrWriter;
[GoMethodHost(typeof(io_test_package.largeWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class io_testᴛlargeWriter;
[GoMethodHost(typeof(io_test_package.noReadFrom)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class io_testᴛnoReadFrom;
[GoMethodHost(typeof(io_test_package.pipeTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class io_testᴛpipeTest;
[GoMethodHost(typeof(io_test_package.readerFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class io_testᴛreaderFunc;
[GoMethodHost(typeof(io_test_package.wantedAndErrReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class io_testᴛwantedAndErrReader;
[GoMethodHost(typeof(io_test_package.writeStringChecker)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class io_testᴛwriteStringChecker;
[GoMethodHost(typeof(io_test_package.writeToChecker)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class io_testᴛwriteToChecker;
[GoMethodHost(typeof(io_test_package.writerFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class io_testᴛwriterFunc;
[GoMethodHost(typeof(io_test_package.zeroErrReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class io_testᴛzeroErrReader;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class io_testᴛbyteAndEOFReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this byteAndEOFReader b, slice<byte> p) => io_test_package.Read⁔(b, p);
}
partial class io_testᴛdataAndErrorBuffer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this ref dataAndErrorBuffer r, slice<byte> p) => io_test_package.Read⁔(ref r, p);
}
partial class io_testᴛerrWriter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this errWriter w, slice<byte> _) => io_test_package.Write⁔(w, _);
}
partial class io_testᴛlargeWriter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this largeWriter w, slice<byte> p) => io_test_package.Write⁔(w, p);
}
partial class io_testᴛnoReadFrom {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Write(this ref noReadFrom w, slice<byte> p) => io_test_package.Write⁔(ref w, p);
}
partial class io_testᴛpipeTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this pipeTest p) => io_test_package.String⁔(p);
}
partial class io_testᴛreaderFunc {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (nint, error) Read(this readerFunc f, slice<byte> p) => io_test_package.Read⁔(f, p);
}
partial class io_testᴛwantedAndErrReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this wantedAndErrReader _, slice<byte> p) => io_test_package.Read⁔(_, p);
}
partial class io_testᴛwriteStringChecker {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) WriteString(this ref writeStringChecker c, @string s) => io_test_package.WriteString⁔(ref c, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Write(this ref writeStringChecker c, slice<byte> p) => io_test_package.Write⁔(ref c, p);
}
partial class io_testᴛwriteToChecker {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (int64, error) WriteTo(this ref writeToChecker wt, Δio.Writer w) => io_test_package.WriteTo⁔(ref wt, w);
}
partial class io_testᴛwriterFunc {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (nint, error) Write(this writerFunc f, slice<byte> p) => io_test_package.Write⁔(f, p);
}
partial class io_testᴛzeroErrReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this zeroErrReader r, slice<byte> p) => io_test_package.Read⁔(r, p);
}
// </MethodForwarders>
