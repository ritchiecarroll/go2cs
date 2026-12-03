// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.fmt_package;
global using static global::go.fmt_internal_test_package;

// <ImportedTypeAliases>
using fmt = go.fmt_package;
// </ImportedTypeAliases>

using go;
using static global::go.fmt_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("696e746572666163657b556e777261702829205b5d6572726f727d", "splitErr_type")]
[assembly: GoDynamicTypeLift("7374727563747b636f756e7420696e743b206465736320737472696e673b20666e2066756e6328297d", "mallocTestᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b666d7420737472696e673b20696e205b5d616e793b206f757420737472696e677d", "startestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b666d7420737472696e673b20696e20616e793b206f757420737472696e677d", "panictestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b666d7420737472696e673b2076616c20616e793b206f757420737472696e677d", "fmtTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b666d7420737472696e673b2076616c20666d745f746573742e53453b206f757420737472696e677d", "reorderTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b666f726d617420737472696e673b207620616e797d", "eofTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e20737472696e673b206f757420737472696e677d", "flagtestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e20737472696e673b2076616c20616e793b206f757420737472696e677d", "formatterFlagTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6e616d6520737472696e673b20662066756e6328737472696e672920696f2e5265616465727d", "readersᴛ1")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<BenchmarkScanRecursiveIntReaderWrapper_buf, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<BenchmarkScanRecursiveIntReaderWrapper_buf, io_package.Reader>]
[assembly: GoImplement<TestLineByLineFscanf_r, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<TestLineByLineFscanf_r, io_package.Reader>]
[assembly: GoImplement<bufio_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<eofCounter, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<errString, error>]
[assembly: GoImplement<fmt_package.ScanState, io_package.Reader>]
[assembly: GoImplement<fmt_package.State, io_package.Writer>]
[assembly: GoImplement<readers_type, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<readers_type, io_package.Reader>]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<testState, fmt_package.State>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(IntString))]
[assembly: GoFieldAccess(typeof(Recur))]
[assembly: GoFieldAccess(typeof(RecursiveInt))]
[assembly: GoFieldAccess(typeof(eofCounter))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("fmt/errors_test.go", "errors_test.cs", "AB0cppSCAEeWAYCCpICCpICSAAkKgoKUyg==")]
[assembly: GoPositionMap("fmt/fmt_test.go", "fmt_test.cs", "ADpSgoKCgoK6koLIkpKSAAsYAA0cgsqCABUigtwACRSSyIKmuIKmuIKCAAgIAIEJxA+iABAGgoKCgoKClIK0grSCtIK0grSCpIKCgoKmlIKmlAAFEKKCgoKCgoKCgpSClIKUgpSCgpSCgoKCgoKCggAQGAAlVIKCgoLKgoKCyoKCgvqCgoLKgoKCyoKCkoLKgoKCyoKCgsqCgoLKgoKCyoKCgsqCgoLKgoKCyoKCgsqCgoLKgoKSgsqCgpKCyoKCgoLKgoKSgvqCgoKCgsqigoKCuKKCgoKCuKKCgoKCABUQmqKioqKioqKigKKAgKKAgKKAooCigICigICigICigKKAooC2gqSioqIACQqClLSkgoKC/oKCgoKmgIKkgIKkguYADyaCgoKCggAVCoKMgoKCAAQQgoKCpoKCyoKCgoKUgoKClIKCvKKCgoKmgoL6goKCgpSCgoKUgpSC5oKCgoKClIKCgryigoKCvKKCgoL6koKCgoKUgoKUgoK4oPQAHEKCgoKCAAkWkgAHEpIABxKS9gAQKoKCgoIAEBqigoLK5oKCgoKClIKCgoK4poKCygAPBIKGgoKCggAICAA9hAGCgoKCAAwKggAHHIKCggALGoKCgoKClIK4goKCgoKUguiCgoKCgpSCvtI=", "1297-1301:1;1305-1309:1;1313-1317:1;1321-1325:1;1330-1334:1;1338-1342:1;1346-1350:1;1354-1358:1;1362-1366:1;1370-1374:1;1378-1382:1;1386-1390:1;1394-1398:1;1402-1406:1;1411-1415:1;1420-1424:1;1429-1433:1;1438-1442:1;1446-1452:1", "", "188=zeroFill/1/12/220,zeroFill/2/12/251,zeroFill/3/12/252,zeroFill/4/12/253,zeroFill/5/12/254,zeroFill/6/12/255,zeroFill/7/12/256,zeroFill/8/12/257,zeroFill/9/12/275,zeroFill/10/12/276,zeroFill/11/12/350,zeroFill/12/12/351,ValueOf/1/36/570,ValueOf/2/36/599,ValueOf/3/36/601,ValueOf/4/36/603,ValueOf/5/36/604,Method/1/4/604,ValueOf/6/36/606,ValueOf/7/36/608,ValueOf/8/36/610,ValueOf/9/36/612,ValueOf/10/36/613,Method/2/4/613,ValueOf/11/36/615,ValueOf/12/36/616,Field/1/6/616,ValueOf/13/36/618,ValueOf/14/36/619,Field/2/6/619,ValueOf/15/36/623,ValueOf/16/36/625,ValueOf/17/36/627,ValueOf/18/36/628,Method/3/4/628,ValueOf/19/36/630,ValueOf/20/36/632,ValueOf/21/36/634,ValueOf/22/36/636,ValueOf/23/36/637,Method/4/4/637,ValueOf/24/36/639,ValueOf/25/36/640,Field/3/6/640,ValueOf/26/36/642,ValueOf/27/36/643,Field/4/6/643,ValueOf/28/36/656,ValueOf/29/36/657,ValueOf/30/36/764,Month/1/2/808,Month/2/2/809,ValueOf/31/36/954,Field/5/6/954,String/1/1/954,ValueOf/32/36/955,Field/6/6/955,ValueOf/33/36/958,ValueOf/34/36/959,ValueOf/35/36/960,ValueOf/36/36/984;2073=args/1/23/5,args/2/23/6,args/3/23/7,args/4/23/8,args/5/23/9,args/6/23/10,args/7/23/11,args/8/23/13,args/9/23/14,args/10/23/15,args/11/23/16,args/12/23/19,args/13/23/20,args/14/23/21,args/15/23/22,args/16/23/23,args/17/23/24,args/18/23/25,args/19/23/26,args/20/23/27,args/21/23/28,args/22/23/29,args/23/23/30")]
[assembly: GoPositionMap("fmt/scan_test.go", "scan_test.cs", "AH+sAYKCgpSCgpSCAAwYooKmgoKUgtoAYcQBAMwBmgMAKi4ALEoABiSCgoKCgoKClIKUgoKmgoKUgoLKgrKSyoKyksqCgoKCgpSUgoKUgoKmgoKUgoIACAqUgoKCgoKUgsqCgoKCgoKClIKUgriCgriCgoKCgoKClIKUgoKUgriCgriCgoKCgoKCgoKUlIKUgoKmgoKClIKCyoKykgAICoKCgoKClIKUgpSCgpSClIL6kpKCgpSClIKUgoKUgqaCgpSCAAgIgoKCgoKCggAICIKCgoKCguiCgpKCgoKCAAkUsoKClAAKCqKCgoKClIKUgoKUgoKUgpSCvKKSgoKUgpSCgpSCpoKClIL4ABMugoKAgqSAgt6igoKCgoKUgpSCgpSCAAUQwoKCgoKUgoKmgvaChJKCgpSClIKWkoKClIKUgpaSgoKUgoKC/KKCkoKClIKClIIACxiCgoKCpoKigoKUgpSClIIACxiygoKUgoKCgpSUgqzygoKClIKCgpSUgpSCgoKUpoKCgoKUpoKCkoIABxCCgoKCgoKUgoKClJSCuKKCgoKCgoKCuKKCgoKCgoKC+KKCgoKCgoKCABEMopKCgpSCgpSCgriClIKClIKCgpSCgpSClIKClIKCgriCggAJCIKSAAUUgoKClIIACwqCkgAFFoKCgpSClIIADAqCkgApYIKCgoKUlIKUgpSCAAYSkoKCgpSCpoKCgoKUgpSC", "87-87:1;534-536:1;542-544:1;677-679:1;1068-1071:1;1142-1151:1", "", "515=args/1/47/2,args/2/47/2,args/3/47/3,args/4/47/3,args/5/47/4,args/6/47/4,args/7/47/5,args/8/47/5,args/9/47/6,args/10/47/6,args/11/47/7,args/12/47/7,args/13/47/8,args/14/47/8,args/15/47/9,args/16/47/9,args/17/47/10,args/18/47/10,args/19/47/11,args/20/47/11,args/21/47/12,args/22/47/12,args/23/47/15,args/24/47/15,args/25/47/16,args/26/47/16,args/27/47/19,args/28/47/20,args/29/47/20,args/30/47/21,args/31/47/21,args/32/47/22,args/33/47/23,args/34/47/24,args/35/47/24,args/36/47/25,args/37/47/25,args/38/47/26,args/39/47/26,args/40/47/27,args/41/47/27,args/42/47/28,args/43/47/28,args/44/47/31,args/45/47/31,args/46/47/34,args/47/47/34")]
[assembly: GoPositionMap("fmt/state_test.go", "state_test.cs", "ABMolIKmgqaCpoLKgoKCgpSCgpSCgpQACAaCAAsggoKC")]
[assembly: GoPositionMap("fmt/stringer_test.go", "stringer_test.cs", "ABw6goKCgoKCgoKCgoKCgoKClIKCAA0IgoKCgoKCgoI=")]
// </GoSourcePositionMaps>

namespace go;

using static global::go.fmt_test_package;
using fmt = go.fmt_package;

[GoPackage("fmt_test")]
public static partial class fmt_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface splitErr_type {}
    internal partial struct BenchmarkScanRecursiveIntReaderWrapper_buf {}
    internal partial struct TestErrorf_type {}
    internal partial struct TestFormatString_type {}
    internal partial struct TestLineByLineFscanf_r {}
    [GoLocalName("A")] internal partial struct TestNilDoesNotBecomeTyped_A {}
    [GoLocalName("B")] internal partial struct TestNilDoesNotBecomeTyped_B {}
    internal partial struct TestParsenum_testCases {}
    internal partial struct TestScanNewlinesAreSpaces_type {}
    internal partial struct TestScanfNewlineMatchFormat_type {}
    internal partial struct TestScanlnNewlinesTerminate_type {}
    [GoLocalName("T")] internal partial struct TestStructPrinter_T {}
    internal partial struct TestStructPrinter_type {}
    internal partial struct byteFormatter {}
    internal partial struct byteStringer {}
    internal partial struct eofCounter {}
    internal partial struct eofTestsᴛ1 {}
    internal partial struct errString {}
    internal partial struct flagPrinter {}
    internal partial struct flagtestsᴛ1 {}
    internal partial struct fmtTestsᴛ1 {}
    internal partial struct formatterFlagTestsᴛ1 {}
    internal partial struct hexBytes {}
    [GoLocalName("P")] internal partial struct mallocTest_P {}
    [GoLocalName("P")] internal partial struct mallocTest_Pᴛ1 {}
    internal partial struct mallocTestᴛ1 {}
    internal partial struct panictestsᴛ1 {}
    internal partial struct readers_type {}
    internal partial struct readersᴛ1 {}
    internal partial struct renamedBool {}
    internal partial struct renamedBytes {}
    internal partial struct renamedComplex128 {}
    internal partial struct renamedComplex64 {}
    internal partial struct renamedFloat32 {}
    internal partial struct renamedFloat64 {}
    internal partial struct renamedInt {}
    internal partial struct renamedInt16 {}
    internal partial struct renamedInt32 {}
    internal partial struct renamedInt64 {}
    internal partial struct renamedInt8 {}
    internal partial struct renamedString {}
    internal partial struct renamedUint {}
    internal partial struct renamedUint16 {}
    internal partial struct renamedUint32 {}
    internal partial struct renamedUint64 {}
    internal partial struct renamedUint8 {}
    internal partial struct renamedUintptr {}
    internal partial struct reorderTestsᴛ1 {}
    internal partial struct runeScanner {}
    internal partial struct startestsᴛ1 {}
    internal partial struct testState {}
    internal partial struct writeStringFormatter {}
    public partial struct A {}
    public partial struct B {}
    public partial struct C {}
    public partial struct F {}
    public partial struct G {}
    public partial struct I {}
    public partial struct IntString {}
    public partial struct P {}
    public partial struct PanicF {}
    public partial struct PanicGo {}
    public partial struct PanicS {}
    public partial struct Recur {}
    public partial struct RecursiveInt {}
    public partial struct S {}
    public partial struct SE {}
    public partial struct SI {}
    public partial struct ScanTest {}
    public partial struct ScanfMultiTest {}
    public partial struct ScanfTest {}
    public partial struct TB {}
    public partial struct TF {}
    public partial struct TF32 {}
    public partial struct TF64 {}
    public partial struct TI {}
    public partial struct TI16 {}
    public partial struct TI32 {}
    public partial struct TI64 {}
    public partial struct TI8 {}
    public partial struct TS {}
    public partial struct TU {}
    public partial struct TU16 {}
    public partial struct TU32 {}
    public partial struct TU64 {}
    public partial struct TU8 {}
    public partial struct TUI {}
    public partial struct TwoLines {}
    public partial struct U {}
    public partial struct Xs {}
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
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸrace() => builtin.initPackage(typeof(@internal.race_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtestingꓸiotest() => builtin.initPackage(typeof(go.testing.iotest_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸunicode() => builtin.initPackage(typeof(unicode_package));
    [GoInit] internal static void initᴛᴛimportꓸunicodeꓸutf8() => builtin.initPackage(typeof(go.unicode.utf8_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.fmt_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(fmt_test_package.F)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛF;
[GoMethodHost(typeof(fmt_test_package.Fn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛFn;
[GoMethodHost(typeof(fmt_test_package.G)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛG;
[GoMethodHost(typeof(fmt_test_package.I)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛI;
[GoMethodHost(typeof(fmt_test_package.IntString)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛIntString;
[GoMethodHost(typeof(fmt_test_package.P)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛP;
[GoMethodHost(typeof(fmt_test_package.PanicF)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛPanicF;
[GoMethodHost(typeof(fmt_test_package.PanicGo)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛPanicGo;
[GoMethodHost(typeof(fmt_test_package.PanicS)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛPanicS;
[GoMethodHost(typeof(fmt_test_package.Recur)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛRecur;
[GoMethodHost(typeof(fmt_test_package.RecursiveInt)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛRecursiveInt;
[GoMethodHost(typeof(fmt_test_package.TB)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛTB;
[GoMethodHost(typeof(fmt_test_package.TF)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛTF;
[GoMethodHost(typeof(fmt_test_package.TF32)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛTF32;
[GoMethodHost(typeof(fmt_test_package.TF64)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛTF64;
[GoMethodHost(typeof(fmt_test_package.TI)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛTI;
[GoMethodHost(typeof(fmt_test_package.TI16)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛTI16;
[GoMethodHost(typeof(fmt_test_package.TI32)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛTI32;
[GoMethodHost(typeof(fmt_test_package.TI64)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛTI64;
[GoMethodHost(typeof(fmt_test_package.TI8)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛTI8;
[GoMethodHost(typeof(fmt_test_package.TS)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛTS;
[GoMethodHost(typeof(fmt_test_package.TU)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛTU;
[GoMethodHost(typeof(fmt_test_package.TU16)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛTU16;
[GoMethodHost(typeof(fmt_test_package.TU32)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛTU32;
[GoMethodHost(typeof(fmt_test_package.TU64)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛTU64;
[GoMethodHost(typeof(fmt_test_package.TU8)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛTU8;
[GoMethodHost(typeof(fmt_test_package.TUI)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛTUI;
[GoMethodHost(typeof(fmt_test_package.TwoLines)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛTwoLines;
[GoMethodHost(typeof(fmt_test_package.Xs)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛXs;
[GoMethodHost(typeof(fmt_test_package.byteFormatter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛbyteFormatter;
[GoMethodHost(typeof(fmt_test_package.byteStringer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛbyteStringer;
[GoMethodHost(typeof(fmt_test_package.eofCounter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛeofCounter;
[GoMethodHost(typeof(fmt_test_package.errString)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛerrString;
[GoMethodHost(typeof(fmt_test_package.flagPrinter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛflagPrinter;
[GoMethodHost(typeof(fmt_test_package.hexBytes)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛhexBytes;
[GoMethodHost(typeof(fmt_test_package.runeScanner)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛruneScanner;
[GoMethodHost(typeof(fmt_test_package.testState)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛtestState;
[GoMethodHost(typeof(fmt_test_package.writeStringFormatter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class fmt_testᴛwriteStringFormatter;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class fmt_testᴛF {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Format(this F f, fmt.State s, rune c) => fmt_test_package.Format⁔(f, s, c);
}
partial class fmt_testᴛFn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Fn fn) => fmt_test_package.String⁔(fn);
}
partial class fmt_testᴛG {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string GoString(this G g) => fmt_test_package.GoString⁔(g);
}
partial class fmt_testᴛI {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this I i) => fmt_test_package.String⁔(i);
}
partial class fmt_testᴛIntString {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Scan(this ж<IntString> Ꮡs, fmt.ScanState state, rune verb) => fmt_test_package.Scan⁔(Ꮡs, state, verb);
}
partial class fmt_testᴛP {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref P p) => fmt_test_package.String⁔(ref p);
}
partial class fmt_testᴛPanicF {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Format(this PanicF p, fmt.State f, rune c) => fmt_test_package.Format⁔(p, f, c);
}
partial class fmt_testᴛPanicGo {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string GoString(this PanicGo p) => fmt_test_package.GoString⁔(p);
}
partial class fmt_testᴛPanicS {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this PanicS p) => fmt_test_package.String⁔(p);
}
partial class fmt_testᴛRecur {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ж<Recur> Ꮡr) => fmt_test_package.String⁔(Ꮡr);
}
partial class fmt_testᴛRecursiveInt {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error /*err*/ Scan(this ж<RecursiveInt> Ꮡr, fmt.ScanState state, rune verb) => fmt_test_package.Scan⁔(Ꮡr, state, verb);
}
partial class fmt_testᴛTB {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this TB v) => fmt_test_package.String⁔(v);
}
partial class fmt_testᴛTF {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this TF v) => fmt_test_package.String⁔(v);
}
partial class fmt_testᴛTF32 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this TF32 v) => fmt_test_package.String⁔(v);
}
partial class fmt_testᴛTF64 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this TF64 v) => fmt_test_package.String⁔(v);
}
partial class fmt_testᴛTI {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this TI v) => fmt_test_package.String⁔(v);
}
partial class fmt_testᴛTI16 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this TI16 v) => fmt_test_package.String⁔(v);
}
partial class fmt_testᴛTI32 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this TI32 v) => fmt_test_package.String⁔(v);
}
partial class fmt_testᴛTI64 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this TI64 v) => fmt_test_package.String⁔(v);
}
partial class fmt_testᴛTI8 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this TI8 v) => fmt_test_package.String⁔(v);
}
partial class fmt_testᴛTS {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this TS v) => fmt_test_package.String⁔(v);
}
partial class fmt_testᴛTU {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this TU v) => fmt_test_package.String⁔(v);
}
partial class fmt_testᴛTU16 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this TU16 v) => fmt_test_package.String⁔(v);
}
partial class fmt_testᴛTU32 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this TU32 v) => fmt_test_package.String⁔(v);
}
partial class fmt_testᴛTU64 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this TU64 v) => fmt_test_package.String⁔(v);
}
partial class fmt_testᴛTU8 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this TU8 v) => fmt_test_package.String⁔(v);
}
partial class fmt_testᴛTUI {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this TUI v) => fmt_test_package.String⁔(v);
}
partial class fmt_testᴛTwoLines {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Scan(this ref TwoLines t, fmt.ScanState state, rune verb) => fmt_test_package.Scan⁔(ref t, state, verb);
}
partial class fmt_testᴛXs {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Scan(this ref Xs x, fmt.ScanState state, rune verb) => fmt_test_package.Scan⁔(ref x, state, verb);
}
partial class fmt_testᴛbyteFormatter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Format(this byteFormatter _Δp0, fmt.State f, rune _Δp2) => fmt_test_package.Format⁔(_Δp0, f, _Δp2);
}
partial class fmt_testᴛbyteStringer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this byteStringer _) => fmt_test_package.String⁔(_);
}
partial class fmt_testᴛeofCounter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this ref eofCounter ec, slice<byte> b) => fmt_test_package.Read⁔(ref ec, b);
}
partial class fmt_testᴛerrString {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this errString e) => fmt_test_package.Error⁔(e);
}
partial class fmt_testᴛflagPrinter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Format(this flagPrinter _, fmt.State f, rune c) => fmt_test_package.Format⁔(_, f, c);
}
partial class fmt_testᴛhexBytes {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Scan(this ref hexBytes h, fmt.ScanState ss, rune verb) => fmt_test_package.Scan⁔(ref h, ss, verb);
}
partial class fmt_testᴛruneScanner {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Scan(this ref runeScanner rs, fmt.ScanState state, rune verb) => fmt_test_package.Scan⁔(ref rs, state, verb);
}
partial class fmt_testᴛtestState {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Write(this testState s, slice<byte> b) => fmt_test_package.Write⁔(s, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint wid, bool ok) Width(this testState s) => fmt_test_package.Width⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint prec, bool ok) Precision(this testState s) => fmt_test_package.Precision⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Flag(this testState s, nint c) => fmt_test_package.Flag⁔(s, c);
}
partial class fmt_testᴛwriteStringFormatter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Format(this writeStringFormatter sf, fmt.State f, rune c) => fmt_test_package.Format⁔(sf, f, c);
}
// </MethodForwarders>
