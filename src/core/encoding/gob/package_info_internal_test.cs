// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static go.encoding.gob_package;
using static go.encoding.gob_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b4120696e747d", "Δtype")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<Float, Squarer>]
[assembly: GoImplement<Int, Squarer>]
[assembly: GoImplement<benchmarkBuf, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<go.encoding.gob_internal_test_package.Point, Squarer>]
[assembly: GoImplement<go.encoding.gob_internal_test_package.Vector, Squarer>]
[assembly: GoImplement<interfaceIndirectTestT, interfaceIndirectTestI>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(BasicInterfaceItem))]
[assembly: GoFieldAccess(typeof(Bug0Inner))]
[assembly: GoFieldAccess(typeof(Bug0Outer))]
[assembly: GoFieldAccess(typeof(ByteStruct))]
[assembly: GoFieldAccess(typeof(ET0))]
[assembly: GoFieldAccess(typeof(ET1))]
[assembly: GoFieldAccess(typeof(GobTest0))]
[assembly: GoFieldAccess(typeof(GobTest1))]
[assembly: GoFieldAccess(typeof(GobTest3))]
[assembly: GoFieldAccess(typeof(GobTest5))]
[assembly: GoFieldAccess(typeof(GobTest6))]
[assembly: GoFieldAccess(typeof(GobTest7))]
[assembly: GoFieldAccess(typeof(GobTestArrayEncDec))]
[assembly: GoFieldAccess(typeof(GobTestIgnoreEncoder))]
[assembly: GoFieldAccess(typeof(GobTestIndirectArrayEncDec))]
[assembly: GoFieldAccess(typeof(GobTestIndirectEncDec))]
[assembly: GoFieldAccess(typeof(GobTestValueEncDec))]
[assembly: GoFieldAccess(typeof(Indirect))]
[assembly: GoFieldAccess(typeof(InterfaceItem))]
[assembly: GoFieldAccess(typeof(NewType0))]
[assembly: GoFieldAccess(typeof(PtrInterfaceItem))]
[assembly: GoFieldAccess(typeof(StringStruct))]
[assembly: GoFieldAccess(typeof(TestEndToEnd_T1))]
[assembly: GoFieldAccess(typeof(TestNesting_RT))]
[assembly: GoFieldAccess(typeof(gobDecoderBug0))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("encoding/gob/codec_test.go", "codec_test.cs", "ABYoAAcQABAmwoKUlILMkoKCgoKCgoKmgoKCgoKClIKmlIKCgoKCgoKClJaSlIKCgoKCprimgoKmppSCgoKmooKCguqipoKCgoKCktqCgoKCgoKS2oKCgoKCgpLagoKCgoKCktqCgoKCgoKS2oKCgoKCgpLagoKCgoKCktqCgoKCgoKS2oKCgoKCgpLagoKCgoKCktqCgoKCgoKS2oKCgoKCgpLagoKCgoKCktqCgoKCgoKS2oKCgoKCgpLasoKCgpSCgpSCgoKC6qKmgoKCgoKCuIKCgoKCgsqCgoKCgoLKgoKCgoKCyoKCgoKCgsqCgoKCgoLKgoKCgoKCyoKCgoKCgsqCgoKCgoLKgoKCgoKCyoKCgoKCgsqCgoKCgoLKgoKCgoKCyoKCgoKCgsqCgoKCgoLKgoKCgoKCyoKCgoKCgsqCgoKCgoIAJwqCAAAygoKCgoKCgoKCgoKCgoKCgoKCgoIAEiaCgoKUgoKClIKmgpSCAD8IggAAFIKCgqaCpoqCgoKUpoKCgoK4gqaKgoKClKaCgoKCuIKmioKCgpSmgoKCgriCpoiCgoK4gqaIgoKCuIKmiIKCgriCpoqCgoK4gqaKgoKCAA8IgoqCgoKCgoKCgoKUgpSClIIAFzCEkoKCgoKCgoKCgoKCgoKCgoKCqJKCgoKCgoKCgoKCgoKCgoK4goKCgoKCuIKCgoKCuIKCgoKCgoKCABIggoKCgoKCgoKUgoKUggAWJIKCgoKCgoKCgoKCgoKUgoKClIKClIIACwiChIKCgoKCAB4ilIKCgoKCgoKCgoKCgoKCgoKCgoKClIKUgpSCpoKCgoKCgoKCgpSClIKUggAKFoLKgsqCgoKU7oIAGCKCgqaCgpSCgoKCgqaCgoKUgpSClIKUgpSCpoKUgoKCgpSCABIggoIACBKCgqaCgoKUgqaAgqSAggARGqKCgoLKgoKCpoKCgqaAgqSAgsiCgqaCgpSCgoKCgqaCgoKUgpSCAA0WgoKCgoKCgoKCgoKCgpSClIK4AAoWgoKUlIKCgqYAFCqCgoKCgoKCgoKCgqaCgpSCgoKCgpSCgoKClKaygoKAgraCgoK4goKAgqSokoK4AAkUpoKCuKamooKCgoLOwoKmgoKCgIKklIKClNiklIKUgpKCgoKSgoKCpoKCzqKC3IKCgoIAGDKCgoKCgpSCgpSCAA0IgoKClIKClIKClIKClIKClIKClIKClIKCgpSCgpSCgpSCgpSCguiUlIKCgoI=", "1499-1508:1;1500-1505:1.1;1569-1580:1;1581-1592:2;1593-1605:3;1606-1617:4", "", "1662=Invoke/1/1/9", "", "1664:65,1665:21")]
[assembly: GoPositionMap("encoding/gob/encoder_test.go", "encoder_test.cs", "ABgskgATKIKCgoKClIKCgoKUggAMCoSCgoKUkoKClIKClIK4koKClIKClIK4koKClIKClIK4koKClIKClIIALUaCgoKCgoKCgriCgoKCpoKUgriCgoKCgoKClIKCgoKmgpSCpoKCgoKUgpSCuIKClIKCgvyigoKCgoKCgpSCgoKUggALCpKCgrjKgoKCgoKCyoKCgoKClIKCgpT2hIiCggAICISIgoL4goiCgoKCgoKClIL4goiCggANCISIgoIADwiCAAAQgoCCpIKAguiChIKC2IKEgoIACgqSAAUYgoIAFiIADBqCgoKCgoKCgoKUgpSCtIK0gpS2goIAEgqCioKAgqSCgIKCgqaSgIKkgIKCggALFILcsoKCgoKCpoKCggAZMgAOHoKCgoKCgoKClIKCgoKmgoKClIKCgpSCygAIEu6UgoIAEBqCgoKCgoKCooKClIKCpoKClIKClIKClIIAERqCgoKUgoKCgpSCgoKClIK4ggATKIKCgviClIKCgoKCpoKCgoKClIKUgriCgoKCgqaCgoKCgpSClIIACAySgoKCgu6ygoKCgoKCpoKCgoKUkgARHIKCkoKCgoKClIKCgpSClILogoKCggAJFIK4goKCpoKCgpSCAAoMooKCgoKUgoKClIKCgpSC/KKCgpSCgoIACgqSgoKClIKUgoK4goKCgpTE2oLmggAMGgAMIIKCgoKUlIIADgqCgqqCgoKUgoIAEh6iuIKCgoKUgoKCgpSCAAoYgoKCgpSCgoKCpoKCgoIACAy0goKCgqaUgoKUggAJFAANIKKCgoKUgoKCgpSCAA0KgoqUkoKCgqaCgoKCgoIACAqSgpTcgoKAgraCgoCCppqClIKCgpSUpoKCggAICIKMgoKUgoCCtoKAgraCgpaigoKCgqamgtiClIKUggAIDoLslLiCgoI=", "69-81:1;83-95:2;97-109:3;111-123:4;822-822:1;933-943:1;1187-1199:1;1191-1197:1.1", "", "", "", "1076:52,1077:9")]
[assembly: GoPositionMap("encoding/gob/gobencdec_test.go", "gobencdec_test.cs", "ACxikoKCgoIACAaigqaClIKCgqamgqaUgpSCgoKmgqaC5oKClIKmgqaCgqaCpoKCpoKmgoKmgqaCgqaCpoKCpoKmgoIAU6oBgpSCgoKUgoKCgpSCpoKCgoKCgpSCgoKUgryilIKCgpSCgoKClIK8opSCgoKCgpSCgoKClIK6koKCgoKClIKClIKCgoKUgoKCzJKCgoKCgoKCgoKUgoKUgoKCgpSCgoIABBTkgoKCgpSCgoKClIKmgoKClIKCgpSCuqSCgoKClIKCgoKUggANDKKCgoKCgsqCgoCCpIKCgIK2gJKkgJKCgraAkqSAkoKCtoCSpICSgoLMooKCgoKClIKCgIKkgoKAgraAkoKCpICStoCSgoKkgJK2gJKCgqSAkgAJCJSCgoKClIKCgoKUgqaCgoKUgoKClIK6koKCgoKUgoKCgpSCuIKCgpKCgpSCgoKClIK4gpSCgoKUgoKCgpSCuIKUgoKCgoKClIKCgoKUgriClIKCgpSCgoKClIKUggAHEIKmgqaCgoKqooKCgoCCpIKCgIKkggAQJMKCpqKClIKC7oKmgqaCgoKCgoKUgoKCgpSCuIKCgoKCgpSCgoKClIK4lJSCgoKUgvimgoKAkoKmgoKClIKCgoKCgILIgoKUgoKCgIKk", "806-806:1", "", "", "", "887:56,888:9")]
[assembly: GoPositionMap("encoding/gob/timing_test.go", "timing_test.cs", "ABkuooKCgoKUgoKCgoKUgtyCtpK4goaCuIKCgoKCgpSUgviCgpSCppSCgpSigoKmgriCgpSCppSCgqaSgoK4gpKCgoKmgriigoKCgpSCgoKC3IKCgpSmgoKClKaCgoKU5oKCgpSmgoKClAAIErKCgpSCprKClIKCpoKmooKCgoKmgoKUgrSCspSUgoKCgoLcgoKClKaCgoKUpoKCgpSmgoKClJSCgoKUlIKCgpSmgoKClKaigoKClIKCgoKUgoKCgoKCgoKC", "25-41:1;45-47:1;47-50:2;54-56:1;56-59:2;63-71:1;71-74:2;91-96:1;117-122:1;125-131:2;140-151:1;235-251:1")]
[assembly: GoPositionMap("encoding/gob/type_test.go", "type_test.cs", "ABQmAAgSgoKCgoKUqJKCgpSCAAoMkoKClIKClIKCAAkIgoKCgoKUgoKClIKCgpSCgoIACwiCgoKCgoKUgoKClIKCggALCIKCgoKCgpSCgoKUgoKCABoqgoKUgoL8ooQADA6yAAQQgpSCgoKmgpSCAAgKgoSCgpKCgoKCgoKUgoKClKaC6pKCgoKCkoKCgoKClLS0gpSCgoCCgqSAgoKkgIKCpJSC", "201-216:1;229-258:1")]
// </GoSourcePositionMaps>

namespace go.encoding;

using static go.encoding.gob_package;
using static go.encoding.gob_internal_test_package;

[GoPackage("gob")]
public static partial class gob_internal_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoValueClone("a")] partial struct ArrayStruct {}
    [GoValueClone("T")] partial struct DT {}
    [GoValueClone("A")] partial struct Direct {}
    [GoValueClone("A")] partial struct GobTestArrayEncDec {}
    [GoValueClone("Ignore_e")] partial struct IT0 {}
    [GoLocalName("Type5")] [GoValueClone("A", "B")] partial struct TestArray_Type5 {}
    [GoLocalName("Type6")] [GoValueClone("A")] partial struct TestArray_Type6 {}
    [GoLocalName("Rec")] partial struct TestBadRecursiveType_Rec {}
    [GoLocalName("Test")] partial struct TestDecodeErrorMultipleTypes_Test {}
    [GoLocalName("T")] partial struct TestDecodePartial_T {}
    [GoLocalName("Type7")] partial struct TestDefaultsInArray_Type7 {}
    [GoLocalName("T1")] partial struct TestEndToEnd_T1 {}
    [GoLocalName("T2")] partial struct TestEndToEnd_T2 {}
    [GoLocalName("T3")] partial struct TestEndToEnd_T3 {}
    [GoLocalName("mapEntry")] partial struct TestMarshalFloatMap_mapEntry {}
    [GoLocalName("RT")] partial struct TestNesting_RT {}
    [GoLocalName("inputT")] partial struct TestOverflow_inputT {}
    [GoLocalName("outc64")] partial struct TestOverflow_outc64 {}
    [GoLocalName("outf32")] partial struct TestOverflow_outf32 {}
    [GoLocalName("outi16")] partial struct TestOverflow_outi16 {}
    [GoLocalName("outi32")] partial struct TestOverflow_outi32 {}
    [GoLocalName("outi8")] partial struct TestOverflow_outi8 {}
    [GoLocalName("outu16")] partial struct TestOverflow_outu16 {}
    [GoLocalName("outu32")] partial struct TestOverflow_outu32 {}
    [GoLocalName("outu8")] partial struct TestOverflow_outu8 {}
    [GoLocalName("Type1")] partial struct TestPtrTypeToType_Type1 {}
    [GoLocalName("recursiveMap")] partial struct TestRecursiveMapType_recursiveMap {}
    [GoLocalName("recursiveSlice")] partial struct TestRecursiveSliceType_recursiveSlice {}
    [GoLocalName("T")] partial struct TestRegistration_T {}
    [GoLocalName("Type3")] partial struct TestSlice_Type3 {}
    [GoLocalName("T2")] partial struct TestStressParallel_T2 {}
    [GoLocalName("NonStruct")] partial struct TestStructNonStruct_NonStruct {}
    [GoLocalName("Struct")] partial struct TestStructNonStruct_Struct {}
    [GoLocalName("Type2")] partial struct TestTypeToPtrPtrPtrPtrType_Type2 {}
    [GoLocalName("Type0")] partial struct TestTypeToPtrType_Type0 {}
    [GoLocalName("Type4")] partial struct TestValueError_Type4 {}
    [GoValueClone("A")] partial struct isZeroBug {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸgob() => builtin.initPackage(typeof(go.encoding.gob_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸhex() => builtin.initPackage(typeof(go.encoding.hex_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸflag() => builtin.initPackage(typeof(flag_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸmaps() => builtin.initPackage(typeof(maps_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(go.math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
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
[GoMethodHost(typeof(gob_internal_test_package.ArrayStruct)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gob_internal_testᴛArrayStruct;
[GoMethodHost(typeof(gob_internal_test_package.BinaryGobber)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gob_internal_testᴛBinaryGobber;
[GoMethodHost(typeof(gob_internal_test_package.BinaryValueGobber)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gob_internal_testᴛBinaryValueGobber;
[GoMethodHost(typeof(gob_internal_test_package.ByteStruct)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gob_internal_testᴛByteStruct;
[GoMethodHost(typeof(gob_internal_test_package.Float)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gob_internal_testᴛFloat;
[GoMethodHost(typeof(gob_internal_test_package.Gobber)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gob_internal_testᴛGobber;
[GoMethodHost(typeof(gob_internal_test_package.Int)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gob_internal_testᴛInt;
[GoMethodHost(typeof(gob_internal_test_package.Point)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gob_internal_testᴛPoint;
[GoMethodHost(typeof(gob_internal_test_package.StringStruct)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gob_internal_testᴛStringStruct;
[GoMethodHost(typeof(gob_internal_test_package.TextGobber)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gob_internal_testᴛTextGobber;
[GoMethodHost(typeof(gob_internal_test_package.TextValueGobber)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gob_internal_testᴛTextValueGobber;
[GoMethodHost(typeof(gob_internal_test_package.ValueGobber)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gob_internal_testᴛValueGobber;
[GoMethodHost(typeof(gob_internal_test_package.Vector)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gob_internal_testᴛVector;
[GoMethodHost(typeof(gob_internal_test_package.benchmarkBuf)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gob_internal_testᴛbenchmarkBuf;
[GoMethodHost(typeof(gob_internal_test_package.gobDecoderBug0)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gob_internal_testᴛgobDecoderBug0;
[GoMethodHost(typeof(gob_internal_test_package.interfaceIndirectTestT)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gob_internal_testᴛinterfaceIndirectTestT;
[GoMethodHost(typeof(gob_internal_test_package.isZeroBugArray)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gob_internal_testᴛisZeroBugArray;
[GoMethodHost(typeof(gob_internal_test_package.isZeroBugInterface)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gob_internal_testᴛisZeroBugInterface;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class gob_internal_testᴛArrayStruct {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) GobEncode(this ref ArrayStruct a) => gob_internal_test_package.GobEncode⁔(ref a);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GobDecode(this ref ArrayStruct a, slice<byte> data) => gob_internal_test_package.GobDecode⁔(ref a, data);
}
partial class gob_internal_testᴛBinaryGobber {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) MarshalBinary(this ref BinaryGobber g) => gob_internal_test_package.MarshalBinary⁔(ref g);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalBinary(this ж<BinaryGobber> Ꮡg, slice<byte> data) => gob_internal_test_package.UnmarshalBinary⁔(Ꮡg, data);
}
partial class gob_internal_testᴛBinaryValueGobber {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) MarshalBinary(this BinaryValueGobber v) => gob_internal_test_package.MarshalBinary⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalBinary(this ж<BinaryValueGobber> Ꮡv, slice<byte> data) => gob_internal_test_package.UnmarshalBinary⁔(Ꮡv, data);
}
partial class gob_internal_testᴛByteStruct {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) GobEncode(this ref ByteStruct g) => gob_internal_test_package.GobEncode⁔(ref g);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GobDecode(this ж<ByteStruct> Ꮡg, slice<byte> data) => gob_internal_test_package.GobDecode⁔(Ꮡg, data);
}
partial class gob_internal_testᴛFloat {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Square(this Float f) => gob_internal_test_package.Square⁔(f);
}
partial class gob_internal_testᴛGobber {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) GobEncode(this ref Gobber g) => gob_internal_test_package.GobEncode⁔(ref g);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GobDecode(this ж<Gobber> Ꮡg, slice<byte> data) => gob_internal_test_package.GobDecode⁔(Ꮡg, data);
}
partial class gob_internal_testᴛInt {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Square(this Int i) => gob_internal_test_package.Square⁔(i);
}
partial class gob_internal_testᴛPoint {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Square(this Point p) => gob_internal_test_package.Square⁔(p);
}
partial class gob_internal_testᴛStringStruct {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) GobEncode(this ref StringStruct g) => gob_internal_test_package.GobEncode⁔(ref g);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GobDecode(this ref StringStruct g, slice<byte> data) => gob_internal_test_package.GobDecode⁔(ref g, data);
}
partial class gob_internal_testᴛTextGobber {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) MarshalText(this ref TextGobber g) => gob_internal_test_package.MarshalText⁔(ref g);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalText(this ж<TextGobber> Ꮡg, slice<byte> data) => gob_internal_test_package.UnmarshalText⁔(Ꮡg, data);
}
partial class gob_internal_testᴛTextValueGobber {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) MarshalText(this TextValueGobber v) => gob_internal_test_package.MarshalText⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalText(this ж<TextValueGobber> Ꮡv, slice<byte> data) => gob_internal_test_package.UnmarshalText⁔(Ꮡv, data);
}
partial class gob_internal_testᴛValueGobber {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) GobEncode(this ValueGobber v) => gob_internal_test_package.GobEncode⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GobDecode(this ж<ValueGobber> Ꮡv, slice<byte> data) => gob_internal_test_package.GobDecode⁔(Ꮡv, data);
}
partial class gob_internal_testᴛVector {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Square(this Vector v) => gob_internal_test_package.Square⁔(v);
}
partial class gob_internal_testᴛbenchmarkBuf {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this ref benchmarkBuf b, slice<byte> p) => gob_internal_test_package.Read⁔(ref b, p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (byte c, error err) ReadByte(this ref benchmarkBuf b) => gob_internal_test_package.ReadByte⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void reset(this ref benchmarkBuf b) => gob_internal_test_package.reset⁔(ref b);
}
partial class gob_internal_testᴛgobDecoderBug0 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref gobDecoderBug0 br) => gob_internal_test_package.String⁔(ref br);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) GobEncode(this ref gobDecoderBug0 br) => gob_internal_test_package.GobEncode⁔(ref br);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error GobDecode(this ref gobDecoderBug0 br, slice<byte> b) => gob_internal_test_package.GobDecode⁔(ref br, b);
}
partial class gob_internal_testᴛinterfaceIndirectTestT {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool F(this ref interfaceIndirectTestT @this) => gob_internal_test_package.F⁔(ref @this);
}
partial class gob_internal_testᴛisZeroBugArray {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte> b, error e) GobEncode(this isZeroBugArray a) => gob_internal_test_package.GobEncode⁔(a);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GobDecode(this ж<isZeroBugArray> Ꮡa, slice<byte> data) => gob_internal_test_package.GobDecode⁔(Ꮡa, data);
}
partial class gob_internal_testᴛisZeroBugInterface {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte> b, error e) GobEncode(this isZeroBugInterface i) => gob_internal_test_package.GobEncode⁔(i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GobDecode(this ref isZeroBugInterface i, slice<byte> data) => gob_internal_test_package.GobDecode⁔(ref i, data);
}
// </MethodForwarders>
