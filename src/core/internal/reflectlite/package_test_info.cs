// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.@internal.reflectlite_package;
global using static global::go.@internal.reflectlite_internal_test_package;

// <ImportedTypeAliases>
using ast = go.go.ast_package;
using token = go.go.token_package;
// </ImportedTypeAliases>

using go;
using static global::go.@internal.reflectlite_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("696e746572666163657b4628297d", "Δtypeᴛ30")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e743820227265666c6563743a5c226869205c5c78303074686572655c5c745c5c6e5c5c5c225c5c5c5c5c22227d", "typeᴛ27_x")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e743820227265666c6563743a5c2268692074686572655c22227d", "typeᴛ26_x")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e74383b206220696e7433327d", "typeᴛ21_x")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e74383b206220696e74383b206320696e7433327d", "typeᴛ22_x")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e74383b206220696e74383b206320696e74383b206420696e7433327d", "typeᴛ23_x")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e74383b206220696e74383b206320696e74383b206420696e74383b206520696e7433327d", "typeᴛ24_x")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e74383b206220696e74383b206320696e74383b206420696e74383b206520696e74383b206620696e7433327d", "typeᴛ25_x")]
[assembly: GoDynamicTypeLift("7374727563747b63206368616e202a696e7433323b206420666c6f617433327d", "typeᴛ18_x")]
[assembly: GoDynamicTypeLift("7374727563747b632066756e63286368616e202a696e7465726e616c2f7265666c6563746c6974655f746573742e696e74656765722c202a696e7438297d", "typeᴛ20_x")]
[assembly: GoDynamicTypeLift("7374727563747b662066756e632861726773202e2e2e696e74297d", "typeᴛ28_x")]
[assembly: GoDynamicTypeLift("7374727563747b696e7433323b20696e7436347d", "typeᴛ29_x")]
[assembly: GoDynamicTypeLift("7374727563747b6f726967205b5d696e743b206578747261205b5d696e747d", "appendTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b78202a2a696e74387d", "Δtypeᴛ12")]
[assembly: GoDynamicTypeLift("7374727563747b78202a2a696e7465726e616c2f7265666c6563746c6974655f746573742e696e74656765727d", "Δtypeᴛ13")]
[assembly: GoDynamicTypeLift("7374727563747b78205b33325d696e7433327d", "Δtypeᴛ14")]
[assembly: GoDynamicTypeLift("7374727563747b78205b5d696e74387d", "Δtypeᴛ15")]
[assembly: GoDynamicTypeLift("7374727563747b7820616e793b207420616e793b206220626f6f6c7d", "implementsTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b78206368616e3c2d20737472696e677d", "Δtypeᴛ17")]
[assembly: GoDynamicTypeLift("7374727563747b7820666c6f617433327d", "Δtypeᴛ10")]
[assembly: GoDynamicTypeLift("7374727563747b7820666c6f617436347d", "Δtypeᴛ11")]
[assembly: GoDynamicTypeLift("7374727563747b782066756e63286120696e74382c206220696e743332297d", "Δtypeᴛ19")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e7431367d", "Δtypeᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e7433327d", "Δtypeᴛ3")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e7436347d", "Δtypeᴛ4")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e74387d", "Δtypeᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e747d", "Δtype")]
[assembly: GoDynamicTypeLift("7374727563747b78206d61705b737472696e675d696e7433327d", "Δtypeᴛ16")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e743820227265666c6563743a5c226869205c5c78303074686572655c5c745c5c6e5c5c5c225c5c5c5c5c22227d7d", "Δtypeᴛ27")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e743820227265666c6563743a5c2268692074686572655c22227d7d", "Δtypeᴛ26")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e74383b206220696e7433327d7d", "Δtypeᴛ21")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e74383b206220696e74383b206320696e7433327d7d", "Δtypeᴛ22")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e74383b206220696e74383b206320696e74383b206420696e7433327d7d", "Δtypeᴛ23")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e74383b206220696e74383b206320696e74383b206420696e74383b206520696e7433327d7d", "Δtypeᴛ24")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e74383b206220696e74383b206320696e74383b206420696e74383b206520696e74383b206620696e7433327d7d", "Δtypeᴛ25")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b63206368616e202a696e7433323b206420666c6f617433327d7d", "Δtypeᴛ18")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b632066756e63286368616e202a696e7465726e616c2f7265666c6563746c6974655f746573742e696e74656765722c202a696e7438297d7d", "Δtypeᴛ20")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b662066756e632861726773202e2e2e696e74297d7d", "Δtypeᴛ28")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b696e7433323b20696e7436347d7d", "Δtypeᴛ29")]
[assembly: GoDynamicTypeLift("7374727563747b782075696e7431367d", "Δtypeᴛ7")]
[assembly: GoDynamicTypeLift("7374727563747b782075696e7433327d", "Δtypeᴛ8")]
[assembly: GoDynamicTypeLift("7374727563747b782075696e7436347d", "Δtypeᴛ9")]
[assembly: GoDynamicTypeLift("7374727563747b782075696e74387d", "Δtypeᴛ6")]
[assembly: GoDynamicTypeLift("7374727563747b782075696e747d", "Δtypeᴛ5")]
[assembly: GoTypeAlias("Loopy", "object")]
[assembly: GoTypeAlias("Tint2", "go.@internal.reflectlite_test_package.Tint")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<mapError, error>(Pointer = true)]
[assembly: GoImplement<mapError, error>]
[assembly: GoImplement<visitor, go.go.ast_package.Visitor>]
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
[assembly: GoFieldAccess(typeof(go.@internal.abi_package.StructField))]
[assembly: GoFieldAccess(typeof(go.go.ast_package.Field))]
[assembly: GoFieldAccess(typeof(go.go.ast_package.FieldList))]
[assembly: GoFieldAccess(typeof(go.go.ast_package.Ident))]
[assembly: GoFieldAccess(typeof(go.go.ast_package.Package))]
[assembly: GoFieldAccess(typeof(go.go.ast_package.StructType))]
[assembly: GoFieldAccess(typeof(go.go.ast_package.TypeSpec))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("internal/reflectlite/all_test.go", "all_test.cs", "ABkmgqaCAA8ggoKCAJoBCAA/+gEAJWCCgoK4goKCuIKC6IKCgpS0tLS0tLS0tLS0tLS0tLSkgoIAMAqCACaAAbKSgoKCgpSUggAJEgAMGoKCgoLKgpKCgoKCuIKCgoKCAAsIgoKUiIKCAAsGgoaCgpSClIKC+IKSgoKU1s6CgpSCgqbmgoKChoIABxCCgoKCggASKIAAEBaCgpSCpgBBhAGUgIKkgoKClIKCyoKCgriCgoIAKwimAAgSgoKCqJaCgpSGgoKUhoKClIaCgpSGgoKUhoKCrLKClNaCgoIABxKSqKSokoKoyrKCgoKClgAOFKIAHkSCggAICoKClIKUgoKClIK4goKClIKCgqaCgpSCgoIAHAqCgJKCgJQAATKCkJKQkpCSkJKQkpCSkJKQkpCSkJKQkpCSkJKQkpCSkJKQkpCSkJKQkpCSkJKQkpCSkLaCkJKQkpCSkJKQkpCSkJKQkpCSkJKQkpCSkJKQkpCSkJKQkpCSkJKQkpCSkJKQkpCSkLaCgoKmgu6CgoKCgoIACQqEhoKUgoIAExwADiKCgoKCAAgU0oKGgoKiABgqgoKCgoKmgoKCgg==", "350-363:1;441-441:1;798-801:1;808-817:1;818-827:2;822-822:2.1;831-831:1;833-833:2;861-861:3;862-862:4;863-863:5;864-864:6;865-865:7;866-866:8;867-867:9;868-868:10;869-869:11;870-870:12;871-871:13;872-872:14;873-873:15;874-874:16;875-875:17;876-876:18;877-877:19;878-878:20;879-879:21;880-880:22;881-881:23;882-882:24;883-883:25;884-884:26;885-885:27;889-889:28;890-890:29;891-891:30;892-892:31;893-893:32;894-894:33;895-895:34;896-896:35;897-897:36;898-898:37;899-899:38;900-900:39;901-901:40;902-902:41;903-903:42;904-904:43;905-905:44;906-906:45;907-907:46;908-908:47;909-909:48;910-910:49;911-911:50;912-912:51;913-913:52;917-921:1;1003-1005:1", "", "699=NaN/1/10/34,NaN/2/10/34,NaN/3/10/35,NaN/4/10/35,NaN/5/10/36,NaN/6/10/37,NaN/7/10/37,NaN/8/10/38,NaN/9/10/39,NaN/10/10/40;962=TypeOf/1/29/4,Elem/1/4/4,TypeOf/2/29/5,TypeOf/3/29/6,TypeOf/4/29/7,TypeOf/5/29/8,TypeOf/6/29/9,TypeOf/7/29/10,TypeOf/8/29/11,TypeOf/9/29/12,TypeOf/10/29/13,TypeOf/11/29/14,TypeOf/12/29/15,TypeOf/13/29/16,TypeOf/14/29/17,TypeOf/15/29/18,TypeOf/16/29/19,TypeOf/17/29/20,TypeOf/18/29/21,TypeOf/19/29/22,TypeOf/20/29/23,TypeOf/21/29/24,TypeOf/22/29/25,Elem/2/4/25,TypeOf/23/29/26,TypeOf/24/29/27,TypeOf/25/29/28,TypeOf/26/29/29,TypeOf/27/29/30,Elem/3/4/30,TypeOf/28/29/31,TypeOf/29/29/32,Elem/4/4/32", "", "1285:47,1286:9")]
[assembly: GoPositionMap("internal/reflectlite/reflect_mirror_test.go", "reflect_mirror_test.cs", "ABksAA4egoKUlIKmgpSCgoKCgoKU2qaClIaCgqaUggAOCJSCgqamgpTugpKCgpSUgqaCgoKUgoI=", "69-71:1;105-108:1")]
[assembly: GoPositionMap("internal/reflectlite/set_test.go", "set_test.cs", "ABIghqKCgoKCAAgIABAogoIADRSUgpSigoKCgsoADSSigoKCgg==")]
[assembly: GoPositionMap("internal/reflectlite/tostring_test.go", "tostring_test.cs", "ABEmogAKBoKCgpSClKSkpIKkpIKUxoKCgpSUgqSCgoKCgpSUgqSCgoKCpIKkgoKCgoKClJSCpKSk")]
// </GoSourcePositionMaps>

namespace go.@internal;

using static global::go.@internal.reflectlite_test_package;
using ast = global::go.go.ast_package;
using token = global::go.go.token_package;
using ꓸꓸꓸPoint = variadic<reflectlite_test_package.Point>;

[GoPackage("reflectlite_test")]
public static partial class reflectlite_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface notASTExpr {}
    internal partial struct TestBigUnnamedStruct_b {}
    [GoLocalName("Embed")] internal partial struct TestCanSetField_Embed {}
    [GoLocalName("S1")] internal partial struct TestCanSetField_S1 {}
    [GoLocalName("S2")] internal partial struct TestCanSetField_S2 {}
    [GoLocalName("S3")] internal partial struct TestCanSetField_S3 {}
    [GoLocalName("S4")] internal partial struct TestCanSetField_S4 {}
    [GoLocalName("embed")] internal partial struct TestCanSetField_embed {}
    [GoLocalName("testCase")] internal partial struct TestCanSetField_testCase {}
    internal partial struct TestCanSetField_tests {}
    internal partial struct TestImportPath_tests {}
    internal partial struct TestInterfaceValue_inter {}
    [GoLocalName("T")] internal partial struct TestInvalid_T {}
    internal partial struct TestIsNil_doNil {}
    internal partial struct TestIsNil_doNilᴛ1 {}
    internal partial struct TestIsNil_doNilᴛ2 {}
    internal partial struct TestIsNil_doNilᴛ3 {}
    internal partial struct TestIsNil_doNilᴛ4 {}
    internal partial struct TestIsNil_doNilᴛ5 {}
    internal partial struct TestIsNil_doNilᴛ6 {}
    internal partial struct TestIsNil_fi {}
    internal partial struct TestIsNil_mi {}
    internal partial struct TestIsNil_si {}
    internal partial struct TestMirrorWithReflect_type {}
    [GoLocalName("T")] internal partial struct TestSetPanic_T {}
    [GoLocalName("T2")] internal partial struct TestSetPanic_T2 {}
    [GoLocalName("t0")] internal partial struct TestSetPanic_t0 {}
    [GoLocalName("t1")] internal partial struct TestSetPanic_t1 {}
    internal partial struct TestUnaddressableField_localBuffer {}
    internal partial struct appendTestsᴛ1 {}
    internal partial struct big {}
    internal partial struct implementsTestsᴛ1 {}
    internal partial struct integer {}
    internal partial struct mapError {}
    internal partial struct nameTest {}
    internal partial struct notAnExpr {}
    internal partial struct pair {}
    internal partial struct self {}
    internal partial struct typeᴛ18_x {}
    internal partial struct typeᴛ20_x {}
    internal partial struct typeᴛ21_x {}
    internal partial struct typeᴛ22_x {}
    internal partial struct typeᴛ23_x {}
    internal partial struct typeᴛ24_x {}
    internal partial struct typeᴛ25_x {}
    internal partial struct typeᴛ26_x {}
    internal partial struct typeᴛ27_x {}
    internal partial struct typeᴛ28_x {}
    internal partial struct typeᴛ29_x {}
    internal partial struct visitor {}
    [GoLocalName("Loopy", Stored = typeof(object))] public partial interface Loopyᴅ {}
    public partial interface Δtypeᴛ30 {}
    public partial struct A {}
    public partial struct B<T> {}
    public partial struct Basic {}
    public partial struct Ch {}
    public partial struct D1 {}
    public partial struct D2 {}
    public partial struct DeepEqualTest {}
    public partial struct IntPtr {}
    public partial struct IntPtr1 {}
    public partial struct Loop {}
    public partial struct NotBasic {}
    public partial struct Point {}
    public partial struct S {}
    public partial struct T {}
    public partial struct Talias1 {}
    public partial struct Talias2 {}
    public partial struct TheNameOfThisTypeIsExactly255BytesLongSoWhenTheCompilerPrependsTheReflectTestPackageNameAndExtraStarTheLinkerRuntimeAndReflectPackagesWillHaveToCorrectlyDecodeTheSecondLengthByte0123456789_0123456789_0123456789_0123456789_0123456789_012345678 {}
    public partial struct Tint {}
    public partial struct Δtype {}
    public partial struct Δtypeᴛ1 {}
    public partial struct Δtypeᴛ10 {}
    public partial struct Δtypeᴛ11 {}
    public partial struct Δtypeᴛ12 {}
    public partial struct Δtypeᴛ13 {}
    [GoValueClone("x")] public partial struct Δtypeᴛ14 {}
    public partial struct Δtypeᴛ15 {}
    public partial struct Δtypeᴛ16 {}
    public partial struct Δtypeᴛ17 {}
    public partial struct Δtypeᴛ18 {}
    public partial struct Δtypeᴛ19 {}
    public partial struct Δtypeᴛ2 {}
    public partial struct Δtypeᴛ20 {}
    public partial struct Δtypeᴛ21 {}
    public partial struct Δtypeᴛ22 {}
    public partial struct Δtypeᴛ23 {}
    public partial struct Δtypeᴛ24 {}
    public partial struct Δtypeᴛ25 {}
    public partial struct Δtypeᴛ26 {}
    public partial struct Δtypeᴛ27 {}
    public partial struct Δtypeᴛ28 {}
    public partial struct Δtypeᴛ29 {}
    public partial struct Δtypeᴛ3 {}
    public partial struct Δtypeᴛ4 {}
    public partial struct Δtypeᴛ5 {}
    public partial struct Δtypeᴛ6 {}
    public partial struct Δtypeᴛ7 {}
    public partial struct Δtypeᴛ8 {}
    public partial struct Δtypeᴛ9 {}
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
    [GoInit] internal static void initᴛᴛimportꓸgoꓸast() => builtin.initPackage(typeof(global::go.go.ast_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸparser() => builtin.initPackage(typeof(global::go.go.parser_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸtoken() => builtin.initPackage(typeof(global::go.go.token_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸabi() => builtin.initPackage(typeof(global::go.@internal.abi_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸreflectlite() => builtin.initPackage(typeof(global::go.@internal.reflectlite_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(global::go.io.fs_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(global::go.strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(global::go.sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.@internal.reflectlite_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(reflectlite_test_package.Point)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class reflectlite_testᴛPoint;
[GoMethodHost(typeof(reflectlite_test_package.mapError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class reflectlite_testᴛmapError;
[GoMethodHost(typeof(reflectlite_test_package.notAnExpr)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class reflectlite_testᴛnotAnExpr;
[GoMethodHost(typeof(reflectlite_test_package.visitor)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class reflectlite_testᴛvisitor;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class reflectlite_testᴛPoint {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint AnotherMethod(this Point p, nint scale) => reflectlite_test_package.AnotherMethod⁔(p, scale);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Dist(this Point p, nint scale) => reflectlite_test_package.Dist⁔(p, scale);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint GCMethod(this Point p, nint k) => reflectlite_test_package.GCMethod⁔(p, k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NoArgs(this Point p) => reflectlite_test_package.NoArgs⁔(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint TotalDist(this Point p, params ꓸꓸꓸPoint pointsʗp) => reflectlite_test_package.TotalDist⁔(p, pointsʗp);
}
partial class reflectlite_testᴛmapError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this mapError _) => reflectlite_test_package.Error⁔(_);
}
partial class reflectlite_testᴛnotAnExpr {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static token.Pos Pos(this notAnExpr _) => reflectlite_test_package.Pos⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static token.Pos End(this notAnExpr _) => reflectlite_test_package.End⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void exprNode(this notAnExpr _) => reflectlite_test_package.exprNode⁔(_);
}
partial class reflectlite_testᴛvisitor {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool filter(this visitor v, @string name) => reflectlite_test_package.filter⁔(v, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ast.Visitor Visit(this visitor v, ast.Node n) => reflectlite_test_package.Visit⁔(v, n);
}
// </MethodForwarders>
