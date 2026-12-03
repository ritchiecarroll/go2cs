// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
using token = go.go.token_package;
// </ImportedTypeAliases>

using go;
using static go.reflect_package;
using static go.reflect_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("696e746572666163657b4128297d", "TestTypeAssert_type")]
[assembly: GoDynamicTypeLift("696e746572666163657b4469737428696e742920696e747d", "TestMethod_x")]
[assembly: GoDynamicTypeLift("696e746572666163657b4628297d", "Δtypeᴛ35")]
[assembly: GoDynamicTypeLift("696e746572666163657b476574282920696e747d", "TestStructOfWithInterface_Iface")]
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e677d", "TestStructOfEmbeddedIfaceMethodCall_Named")]
[assembly: GoDynamicTypeLift("696e746572666163657b53657428696e74297d", "TestStructOfWithInterface_IfaceSet")]
[assembly: GoDynamicTypeLift("696e746572666163657b537472696e67282920737472696e677d", "BenchmarkSetZero_type_Interface")]
[assembly: GoDynamicTypeLift("696e746572666163657b5728293b207728297d", "TestCallPanic_t0")]
[assembly: GoDynamicTypeLift("696e746572666163657b5828293b207828297d", "TestMethodPkgPath_I")]
[assembly: GoDynamicTypeLift("696e746572666163657b5928293b207928293b207265666c6563745f746573742e497d", "TestMethodPkgPath_i")]
[assembly: GoDynamicTypeLift("696e746572666163657b5928293b207928297d", "TestCallPanic_T1")]
[assembly: GoDynamicTypeLift("696e746572666163657b612866756e632866756e6328696e742920696e74292066756e632866756e6328696e74292920696e74293b206228297d", "typeᴛ33_x")]
[assembly: GoDynamicTypeLift("696e746572666163657b666f6f28297d", "TestTypeAssertAllocs_I")]
[assembly: GoDynamicTypeLift("7265666c6563745f746573742e49", "TestMethodPkgPath_I")]
[assembly: GoDynamicTypeLift("7265666c6563745f746573742e4966616365", "TestStructOfWithInterface_Iface")]
[assembly: GoDynamicTypeLift("7265666c6563745f746573742e4966616365536574", "TestStructOfWithInterface_IfaceSet")]
[assembly: GoDynamicTypeLift("7265666c6563745f746573742e4e616d6564", "TestStructOfEmbeddedIfaceMethodCall_Named")]
[assembly: GoDynamicTypeLift("7265666c6563745f746573742e5431", "TestCallPanic_T1")]
[assembly: GoDynamicTypeLift("7265666c6563745f746573742e7430", "TestCallPanic_t0")]
[assembly: GoDynamicTypeLift("7374727563747b2a7265666c6563745f746573742e53467d", "Δtypeᴛ43")]
[assembly: GoDynamicTypeLift("7374727563747b4120696e743b204220737472696e673b204320626f6f6c7d", "Δtypeᴛ37")]
[assembly: GoDynamicTypeLift("7374727563747b41207374727563747b5820696e747d7d", "Δtypeᴛ38")]
[assembly: GoDynamicTypeLift("7374727563747b426f6f6c20626f6f6c3b20496e7420696e7436343b2055696e742075696e7436343b20466c6f617420666c6f617436343b20436f6d706c657820636f6d706c65783132383b204172726179205b345d7265666c6563742e56616c75653b204368616e206368616e207265666c6563742e56616c75653b2046756e632066756e632829207265666c6563742e56616c75653b20496e7465726661636520696e746572666163657b537472696e67282920737472696e677d3b204d6170206d61705b737472696e675d7265666c6563742e56616c75653b20506f696e746572202a7265666c6563742e56616c75653b20536c696365205b5d7265666c6563742e56616c75653b20537472696e6720737472696e673b20537472756374207265666c6563742e56616c75657d", "BenchmarkSetZero_type")]
[assembly: GoDynamicTypeLift("7374727563747b426f6f6c207265666c6563742e56616c75653b20537472696e67207265666c6563742e56616c75653b204279746573207265666c6563742e56616c75653b204e616d65644279746573207265666c6563742e56616c75653b2042797465734172726179207265666c6563742e56616c75653b20536c696365416e79207265666c6563742e56616c75653b204d6170537472696e67416e79207265666c6563742e56616c75657d", "sourceAllᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4578706f7274656420737472696e673b20756e6578706f7274656420737472696e673b207265666c6563742e4f74686572506b674669656c64733b20696e743b202a7265666c6563745f746573742e787d", "TestFieldPkgPath_i")]
[assembly: GoDynamicTypeLift("7374727563747b46207265666c6563745f746573742e7374727563744669656c64547970657d", "TestStructOf_yᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b473120627974653b204732205b305d2a627974657d", "TestStructOf_iᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b526177426f6f6c20626f6f6c3b20526177537472696e6720737472696e673b205261774279746573205b5d627974653b20526177496e7420696e747d", "sinkAllᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b537472696e6720737472696e673b205820627974653b20592075696e7436343b205a205b335d75696e7431367d", "TestStructOf_i")]
[assembly: GoDynamicTypeLift("7374727563747b546167207265666c6563742e5374727563745461673b204b657920737472696e673b2056616c756520737472696e677d", "tagGetTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5820696e747d", "TestTypeFieldOutOfRangePanic_i")]
[assembly: GoDynamicTypeLift("7374727563747b59205b335d7374727563747b7d7d", "Struct15_X")]
[assembly: GoDynamicTypeLift("7374727563747b592075696e7436347d", "TestStructOf_y")]
[assembly: GoDynamicTypeLift("7374727563747b5f20696e7433327d", "TestIsRegularMemory_iᴛ5")]
[assembly: GoDynamicTypeLift("7374727563747b5f207265666c6563745f746573742e537d", "TestIsRegularMemory_iᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e7431363b206220696e7433327d", "TestIsRegularMemory_iᴛ3")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e743820227265666c6563743a5c226869205c5c78303074686572655c5c745c5c6e5c5c5c225c5c5c5c5c22227d", "typeᴛ31_x")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e743820227265666c6563743a5c2268692074686572655c22227d", "typeᴛ30_x")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e74383b206220696e7433327d", "typeᴛ25_x")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e74383b206220696e74383b206320696e7433327d", "typeᴛ26_x")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e74383b206220696e74383b206320696e74383b206420696e7433327d", "typeᴛ27_x")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e74383b206220696e74383b206320696e74383b206420696e74383b206520696e7433327d", "typeᴛ28_x")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e74383b206220696e74383b206320696e74383b206420696e74383b206520696e74383b206620696e7433327d", "typeᴛ29_x")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e743b206220696e743b206320696e747d", "TestMakeFuncValidReturnAssignments_i")]
[assembly: GoDynamicTypeLift("7374727563747b63206368616e202a696e7433323b206420666c6f617433327d", "typeᴛ22_x")]
[assembly: GoDynamicTypeLift("7374727563747b632066756e63286368616e202a7265666c6563745f746573742e696e74656765722c202a696e7438297d", "typeᴛ24_x")]
[assembly: GoDynamicTypeLift("7374727563747b64205b5d75696e74333220227265666c6563743a5c225441475c22227d", "TestAll_i")]
[assembly: GoDynamicTypeLift("7374727563747b662066756e632861726773202e2e2e696e74297d", "typeᴛ32_x")]
[assembly: GoDynamicTypeLift("7374727563747b6620696e747d", "TestAllocations_type")]
[assembly: GoDynamicTypeLift("7374727563747b6920696e743b205f207265666c6563745f746573742e537d", "TestIsRegularMemory_iᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b6920696e743b2073207265666c6563745f746573742e537d", "TestIsRegularMemory_i")]
[assembly: GoDynamicTypeLift("7374727563747b6920696e747d", "TestCanIntUintFloatComplex_typeᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e207265666c6563742e56616c75653b206f7574207265666c6563742e56616c75657d", "convertTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e742022736f6d653a5c226261725c22227d", "MyStruct1_x")]
[assembly: GoDynamicTypeLift("7374727563747b696e742022736f6d653a5c22666f6f5c22227d", "MyStruct2_x")]
[assembly: GoDynamicTypeLift("7374727563747b696e7433323b20696e7436347d", "typeᴛ34_x")]
[assembly: GoDynamicTypeLift("7374727563747b6d206d61705b737472696e675d696e747d", "TestSetIter_i")]
[assembly: GoDynamicTypeLift("7374727563747b6f726967205b5d696e743b206578747261205b5d696e747d", "appendTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7265666c6563745f746573742e4d7d", "Δtypeᴛ44")]
[assembly: GoDynamicTypeLift("7374727563747b7265666c6563745f746573742e5346473b207265666c6563745f746573742e53467d", "Δtypeᴛ41")]
[assembly: GoDynamicTypeLift("7374727563747b7265666c6563745f746573742e53464748333b207265666c6563745f746573742e5347313b207265666c6563745f746573742e534647323b207265666c6563745f746573742e5346323b204c20696e747d", "Δtypeᴛ42")]
[assembly: GoDynamicTypeLift("7374727563747b7265666c6563745f746573742e5346477d", "Δtypeᴛ39")]
[assembly: GoDynamicTypeLift("7374727563747b7265666c6563745f746573742e7346477d", "Δtypeᴛ40")]
[assembly: GoDynamicTypeLift("7374727563747b73796e632e4d757465783b206f6e63652073796e632e4f6e63653b206e6f772074696d652e54696d653b20696e666f205b5d7265666c6563745f746573742e63617365496e666f7d", "selectWatchᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b746573744e616d6520737472696e673b2076616c20616e793b20657870656374205b5d7265666c6563745f746573742e7374727563744669656c647d", "fieldsTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b747970207265666c6563742e547970653b206f6b20626f6f6c7d", "comparableTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b78202a2a696e74387d", "Δtypeᴛ12")]
[assembly: GoDynamicTypeLift("7374727563747b78202a2a7265666c6563745f746573742e696e74656765727d", "Δtypeᴛ13")]
[assembly: GoDynamicTypeLift("7374727563747b78203c2d6368616e203c2d6368616e20737472696e677d", "Δtypeᴛ20")]
[assembly: GoDynamicTypeLift("7374727563747b78205b33325d696e7433327d", "Δtypeᴛ14")]
[assembly: GoDynamicTypeLift("7374727563747b78205b5d696e74387d", "Δtypeᴛ15")]
[assembly: GoDynamicTypeLift("7374727563747b78205b5d696e747d", "TestAppend_i")]
[assembly: GoDynamicTypeLift("7374727563747b7820616e793b207420616e793b206220626f6f6c7d", "implementsTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7820616e793b207920616e797d", "deepEqualPerfTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b78206368616e20283c2d6368616e20737472696e67297d", "Δtypeᴛ21")]
[assembly: GoDynamicTypeLift("7374727563747b78206368616e3c2d203c2d6368616e20737472696e677d", "Δtypeᴛ19")]
[assembly: GoDynamicTypeLift("7374727563747b78206368616e3c2d206368616e20737472696e677d", "Δtypeᴛ18")]
[assembly: GoDynamicTypeLift("7374727563747b78206368616e3c2d20737472696e677d", "Δtypeᴛ17")]
[assembly: GoDynamicTypeLift("7374727563747b7820666c6f617433327d", "Δtypeᴛ10")]
[assembly: GoDynamicTypeLift("7374727563747b7820666c6f617436347d", "Δtypeᴛ11")]
[assembly: GoDynamicTypeLift("7374727563747b782066756e63286120696e74382c206220696e743332297d", "Δtypeᴛ23")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e742022736f6d653a5c226261725c22227d", "iᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e742022736f6d653a5c22666f6f5c22227d", "iᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e7431367d", "Δtypeᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e7433323b207920696e7431367d", "TestIsRegularMemory_iᴛ4")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e7433327d", "Δtypeᴛ3")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e7436347d", "Δtypeᴛ4")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e74387d", "Δtypeᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e746572666163657b612866756e632866756e6328696e742920696e74292066756e632866756e6328696e74292920696e74293b206228297d7d", "Δtypeᴛ33")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e747d", "Δtype")]
[assembly: GoDynamicTypeLift("7374727563747b78206d61705b737472696e675d696e7433327d", "Δtypeᴛ16")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e743820227265666c6563743a5c226869205c5c78303074686572655c5c745c5c6e5c5c5c225c5c5c5c5c22227d7d", "Δtypeᴛ31")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e743820227265666c6563743a5c2268692074686572655c22227d7d", "Δtypeᴛ30")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e74383b206220696e7433327d7d", "Δtypeᴛ25")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e74383b206220696e74383b206320696e7433327d7d", "Δtypeᴛ26")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e74383b206220696e74383b206320696e74383b206420696e7433327d7d", "Δtypeᴛ27")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e74383b206220696e74383b206320696e74383b206420696e74383b206520696e7433327d7d", "Δtypeᴛ28")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b6120696e74383b206220696e74383b206320696e74383b206420696e74383b206520696e74383b206620696e7433327d7d", "Δtypeᴛ29")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b63206368616e202a696e7433323b206420666c6f617433327d7d", "Δtypeᴛ22")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b632066756e63286368616e202a7265666c6563745f746573742e696e74656765722c202a696e7438297d7d", "Δtypeᴛ24")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b662066756e632861726773202e2e2e696e74297d7d", "Δtypeᴛ32")]
[assembly: GoDynamicTypeLift("7374727563747b78207374727563747b696e7433323b20696e7436347d7d", "Δtypeᴛ34")]
[assembly: GoDynamicTypeLift("7374727563747b782075696e7431367d", "Δtypeᴛ7")]
[assembly: GoDynamicTypeLift("7374727563747b782075696e7433327d", "Δtypeᴛ8")]
[assembly: GoDynamicTypeLift("7374727563747b782075696e7436347d", "Δtypeᴛ9")]
[assembly: GoDynamicTypeLift("7374727563747b782075696e74387d", "Δtypeᴛ6")]
[assembly: GoDynamicTypeLift("7374727563747b782075696e747d", "Δtypeᴛ5")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<EmbedWithUnexpMeth, pinUnexpMeth>]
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
[assembly: GoPositionMap("reflect/export_test.go", "export_test.cs", "AA4ekoKokraeABICgoKCpLaCgqaCuIKClJSCgriCgoKCgqbmooKCgoKCgqa2AAgM3JSClIKClIKCgpQACRyC7oKmwoKCgoKCgoKmpKSkgoI=", "51-56:1")]
// </GoSourcePositionMaps>

namespace go;

using static global::go.reflect_package;
using static global::go.reflect_internal_test_package;
using token = global::go.go.token_package;

[GoPackage("reflect")]
public static partial class reflect_internal_test_package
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
    [GoInit] internal static void initᴛᴛimportꓸflag() => builtin.initPackage(typeof(flag_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸast() => builtin.initPackage(typeof(global::go.go.ast_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸtoken() => builtin.initPackage(typeof(global::go.go.token_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸabi() => builtin.initPackage(typeof(@internal.abi_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸrace() => builtin.initPackage(typeof(@internal.race_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸiter() => builtin.initPackage(typeof(iter_package));
    [GoInit] internal static void initᴛᴛimportꓸmaps() => builtin.initPackage(typeof(maps_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(global::go.math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸruntimeꓸdebug() => builtin.initPackage(typeof(global::go.runtime.debug_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(global::go.sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtestingꓸquick() => builtin.initPackage(typeof(global::go.testing.quick_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(reflect_internal_test_package.EmbedWithUnexpMeth)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class reflect_internal_testᴛEmbedWithUnexpMeth;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class reflect_internal_testᴛEmbedWithUnexpMeth {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void f(this EmbedWithUnexpMeth _) => reflect_internal_test_package.f⁔(_);
}
// </MethodForwarders>
