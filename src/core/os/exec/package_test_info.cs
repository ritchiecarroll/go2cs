// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.os.exec_package;
global using static global::go.os.exec_internal_test_package;

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static global::go.os.exec_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("696e746572666163657b466428292075696e747074727d", "TestStdinClose_type")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<badWriter, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<delayedInfiniteReader, io_package.Reader>]
[assembly: GoImplement<go.net.http_package.HandlerFunc, go.net.http_package.Handler>]
[assembly: GoImplement<os_package.File, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<strings_package.Builder, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<syscall_package.Signal, os_package.Signal>]
[assembly: GoImplement<testing_package.T, testing_package.TB>(Pointer = true)]
[assembly: GoImplement<tickReader, io_package.Reader>(Pointer = true)]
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
[assembly: GoFieldAccess(typeof(global::go.os.exec_package.Error))]
[assembly: GoFieldAccess(typeof(go.net.http.httptest_package.Server))]
[assembly: GoFieldAccess(typeof(go.net.http_package.Server))]
[assembly: GoFieldAccess(typeof(go.os.exec_package.Cmd))]
[assembly: GoFieldAccess(typeof(go.os.exec_package.ExitError))]
[assembly: GoFieldAccess(typeof(os_package.Process))]
[assembly: GoFieldAccess(typeof(time_package.Ticker))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("os/exec/dot_test.go", "dot_test.cs", "ABYkgoKUABYGgqaCgIK2goKUgIKkgpS4goKCgoKCgoCCpIKCgriCgoKCgqaCuIKCgoKClJSC3ICCgoIAFy6CgoKAgraAgraCgrjKgoKCgoIACRSCgoKUgpSUgoKCgqaCgsoADB6SgoKCuLaSgoKCuLaigoKC", "49-101:1;52-99:1.1;120-135:2;137-179:3;181-193:4;182-192:4.1;196-201:5;204-212:6;215-223:7", "", "23=Invoke/1/1/5")]
[assembly: GoPositionMap("os/exec/exec_test.go", "exec_test.cs", "ADJWgoKClIKUgpSClIKCpoKCAA4SwpSCgpQACximgoKCgoLKpoKmpoKCgqaSgoKClIIAAhDSgpSssqiygqrSlIKCgoKUlOoADBqygoKUpqKCuKKCgpSCgoKCgpSSpoKUgoKCgoKCgpSCgoKCgpTKgoKCgpSCgriigqaigoKCgriCgqaigpSCgoKCAA4KgpSCgpSSAAoIgpS4goKClIKCgqaClIKClJIACQiCpoKCgoKClIKC6IKUgoKClIKUgqKCgoKClAAMBoKmgoKUgoKUgpSCAAgIgqaCggAJCIKmgoKCpKSCgqa4gqaCgoKClIKCpoKCgoKUgoKmgoKCgpSCgqaCgoKCgriCgoKCACMIgpSCgriCgoKCgoKUgoKCgoKUpoKUgoKAkraCgoCStoKCgJK2goIAEAySlIKCpoKClIaUlIKCgqKUgqaClJSCAAUQ4pSCgoKUgqiCgpSS7oKUktySgpSUgpT2koK4koKCgqa2goKmgoKCgoKCAAgSgoIAEwqigqYADRymgu6UgsqCgpS2goKUkoKClMikkoKSgoKmgoKUgqSCgoKUgoKmgpSmgoKCuIKAppSCgsaCkoKCggAJFJSCgpSClOSCgoKUlIKCgpSUgoKClJSCgoKUuIKClIKCgoKCgoKCkpKAkqSAkqSCgoKUgv6CgoKU6JKUAA4ggtqC5oKUgoKCggAJCIKUgoKCgpSCgoLogpSCgoKClIKClIKmgpSCgoKUpIIACAiCgoLKlIKSlIKClKSCuIKmuIKCgoKmpoLKgoKUpoKUlAAJBpKUgoKCgpSSAAgIgoKUgoKCggAJCIKUgoKUAAQSgoKCAA0KgpSCgqaCgoL4goKCggALDrKUgoKClIKCpoKUkoK4gqaCooKClKaUgoKUlIKCuKKCgqaCgoKCgpSUgoKCgoKCgpSUgoKCgoKUgraCgoKSgoKmuJSCgpSCgoKUlIKCyoKCkoKC3IKCAAsYgqaigpKUgqaCgqailIKCkoKClKiCgoKmgoK4goKCgoKUgqYAGgaCmuiCgoKCgpSClIKCgILsgoKUlIKClLiCpoKC7oKUgoKAggAIEIKUgoKCgoLuggAIEoKUgoKC3ILugoKUlIKCgoKCuIIABxCCgpSUgoKCgoKUgpSCgoCC/oKClJSCgoKCgpSCpoKCgJS2ggASCoK4gpSCpIKCgqaCooKClIKUlIKCgpTcgpSCpIKCgqaCgtyCgqKCgoKmgqaCgoKClIKCgpTKgpSCpIKCgpSkgoKSgoKUgoKUlIK4gtyClMqClIKkgoKClKSCgoKClIKClJSCuILcgpTKgpSCpIKCgqaCgqKClIKUgoKUgpSClK7CAAESAAoKgpzClIKSlIKCgoKClJKUgoKClKaCpoKSlIKUgoKUpoKCqqKUgqKCgqaCAAwGgoK4goKClIKCpoKCgqaCgoLKgriUgoKCgoKCggAKDJKUgoKUgoKCgg==", "356-359:1;473-477:1;489-495:2;529-533:1;548-558:2;586-595:1;597-608:2;622-630:1;717-717:1;801-807:1;808-814:2;815-822:3;869-884:1;870-883:1.1;1110-1114:1;1121-1127:2;1183-1187:1;1215-1221:2;1266-1268:1;1306-1321:1;1325-1360:2;1366-1384:3;1391-1406:4;1411-1429:5;1435-1456:6;1461-1488:7;1496-1524:1;1509-1513:1.1;1530-1574:2;1552-1557:2.1;1579-1620:3;1594-1598:3.1;1625-1665:4;1639-1643:4.1;1670-1701:5;1684-1687:5.1;1734-1756:1;1760-1770:2;1784-1788:1;1824-1840:1", "", "", "247:25,427:21,879:17,887:17,893:17,916:17,951:25,1167:15,1191:17,1199:17,1447:19,1824:21,1861:21,1913:21,1921:21,1962:21,1970:21,2009:21")]
[assembly: GoPositionMap("os/exec/exec_windows_test.go", "exec_windows_test.cs", "ABYsqIKmooKCgoKClAAKBoKUgoKUgoKCgoKUgoKClIKClIKCAAkIgpSCgoKCgpSCAAgO0oKWkoKCgqakgoKUgg==")]
[assembly: GoPositionMap("os/exec/lp_windows_test.go", "lp_windows_test.cs", "ABswgqaCAAIQ8oKClLS0tuqigpSCgqaClIKUAAQU0oKClKSCgpSSgriCgpSYooKClJKCuIKUAAwaAJEBmALcyoKCprKigqaClIKCpoKCgoKCgqaUlIKUlKaCgoKCgoKUlJSCgpS4goKCgqaClIIAESQAnwHAAtyUspKCpoKUgoKUlIKCgoKUuIKCgpSUgpSmgoKCgqaCpoKCgoKCgpSmggAJDIIACRSCgpSCgoKCpoKC", "90-94:1;109-113:1;288-355:1;540-602:1", "", "", "100:17", "107:46,108:9,127:46,128:9")]
// </GoSourcePositionMaps>

namespace go.os;

using static global::go.os.exec_test_package;

[GoPackage("exec_test")]
public static partial class exec_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface TestStdinClose_type {}
    internal partial struct TestString_tests {}
    internal partial struct badWriter {}
    internal partial struct commandTest {}
    internal partial struct delayedInfiniteReader {}
    internal partial struct lookPathTest {}
    internal partial struct tickReader {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbufio() => builtin.initPackage(typeof(bufio_package));
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸflag() => builtin.initPackage(typeof(flag_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸpoll() => builtin.initPackage(typeof(@internal.poll_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(go.io.fs_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttp() => builtin.initPackage(typeof(go.net.http_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttpꓸhttptest() => builtin.initPackage(typeof(go.net.http.httptest_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸosꓸexec() => builtin.initPackage(typeof(go.os.exec_package));
    [GoInit] internal static void initᴛᴛimportꓸosꓸsignal() => builtin.initPackage(typeof(go.os.signal_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸruntimeꓸdebug() => builtin.initPackage(typeof(go.runtime.debug_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(go.sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸsyscall() => builtin.initPackage(typeof(syscall_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.os.exec_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(exec_test_package.badWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class exec_testᴛbadWriter;
[GoMethodHost(typeof(exec_test_package.delayedInfiniteReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class exec_testᴛdelayedInfiniteReader;
[GoMethodHost(typeof(exec_test_package.tickReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class exec_testᴛtickReader;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class exec_testᴛbadWriter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this ref badWriter w, slice<byte> data) => exec_test_package.Write⁔(ref w, data);
}
partial class exec_testᴛdelayedInfiniteReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this delayedInfiniteReader _, slice<byte> b) => exec_test_package.Read⁔(_, b);
}
partial class exec_testᴛtickReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this ref tickReader r, slice<byte> p) => exec_test_package.Read⁔(ref r, p);
}
// </MethodForwarders>
