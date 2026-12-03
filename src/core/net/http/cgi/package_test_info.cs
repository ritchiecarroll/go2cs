// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.net.http.cgi_package;

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static global::go.net.http.cgi_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<customWriterRecorder, go.net.http_package.ResponseWriter>(Pointer = true)]
[assembly: GoImplement<global::go.net.http.cgi_package.Handler, go.net.http_package.Handler>(Pointer = true)]
[assembly: GoImplement<go.net.http.httptest_package.ResponseRecorder, go.net.http_package.ResponseWriter>(Pointer = true)]
[assembly: GoImplement<go.net.http_package.HandlerFunc, go.net.http_package.Handler>]
[assembly: GoImplement<go.net.http_package.ResponseWriter, io_package.Writer>]
[assembly: GoImplement<io_package.ReadCloser, io_package.Reader>]
[assembly: GoImplement<limitWriter, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<net_package.Conn, io_package.Reader>]
[assembly: GoImplement<net_package.Conn, io_package.Writer>]
[assembly: GoImplement<strings_package.Builder, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<testing_package.T, testing_package.TB>(Pointer = true)]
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
[assembly: GoFieldAccess(typeof(go.net.http.httptest_package.ResponseRecorder))]
[assembly: GoFieldAccess(typeof(go.net.http.httptest_package.Server))]
[assembly: GoFieldAccess(typeof(go.net.http_package.Request))]
[assembly: GoFieldAccess(typeof(go.net.http_package.Response))]
[assembly: GoFieldAccess(typeof(go.net.url_package.URL))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("net/http/cgi/child_test.go", "child_test.cs", "ACMkggAMGoKClICSpICSpICSpICCpICSpIKUgJKkgJKkgJKkgpSClICSAAgIggAJFIKClJKUgviC7oKClIKUkviCAAgSgoKUgpSSuIIABxCCgpSSvKK4goKUgpSClIIADQiCABQyspKCyoKClIKUgoKClII=", "206-228:1", "", "250=Repeat/1/2/16,Repeat/2/2/21;278=NewRequest/1/1/1,NewWriter/1/1/3")]
[assembly: GoPositionMap("net/http/cgi/host_test.go", "host_test.cs", "ACI6tIKCpqaCgoKClIKmpoKCgoLmxoKCgoKCgpS0pIKCgoKmxoKClIKCgqaCpoIACQiCgrgAEiaUgJKkgJIACAiCgrgAEyiCgoKCpoKSgpSCuMrmgoK4AAcQ5oKCuO6mgoKm3AAHGLKCpsqsggAICoKCuO4ADQaCgoy47qaCAAgIkoIACA64goKSAAoKgoK4goCSpICSAAgIgoKCgpTKuAAIENKUuIKkgoKUgoKClIKClJKCgoKmgpSClIKCgoKClJTYooKCgoKCuPiCgpLKppSCgrim5oKClJIACBLcAAgGgoKC3IKCgpIACAiCAAkagoKC", "260-264:1;348-351:1", "", "368=chunk/1/4/5,chunk/2/4/5,chunk/3/4/5,chunk/4/4/5", "475:17")]
[assembly: GoPositionMap("net/http/cgi/integration_test.go", "integration_test.cs", "ACA2opS4ABImlICSpICSAAkSggALELKClIKClIKU6qKUuIKCgoKUgoL8opS4poKSAAkMopS4poIACAaClLgAFDKyooKCgoIACQ6AwsKUgrimgoI=", "179-186:1", "", "195=Repeat/1/2/16,Repeat/2/2/21")]
// </GoSourcePositionMaps>

namespace go.net.http;

using static global::go.net.http.cgi_internal_test_package;

[GoPackage("cgi")]
public static partial class cgi_internal_test_package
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
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(go.@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttp() => builtin.initPackage(typeof(go.net.http_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttpꓸhttptest() => builtin.initPackage(typeof(go.net.http.httptest_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸurl() => builtin.initPackage(typeof(go.net.url_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(go.path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.net.http.cgi_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(cgi_internal_test_package.customWriterRecorder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cgi_internal_testᴛcustomWriterRecorder;
[GoMethodHost(typeof(cgi_internal_test_package.limitWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cgi_internal_testᴛlimitWriter;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class cgi_internal_testᴛcustomWriterRecorder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Write(this ref customWriterRecorder r, slice<byte> p) => cgi_internal_test_package.Write⁔(ref r, p);
}
partial class cgi_internal_testᴛlimitWriter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Write(this ref limitWriter w, slice<byte> p) => cgi_internal_test_package.Write⁔(ref w, p);
}
// </MethodForwarders>
