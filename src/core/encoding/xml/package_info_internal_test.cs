// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
using xml = go.encoding.xml_package;
// </ImportedTypeAliases>

using go;
using static go.encoding.xml_package;
using static go.encoding.xml_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b4920696e747d", "Child_G")]
[assembly: GoDynamicTypeLift("7374727563747b56616c756520616e793b2045727220737472696e673b204b696e64207265666c6563742e4b696e647d", "marshalErrorTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b56616c756520616e793b20457870656374584d4c20737472696e673b204d61727368616c4f6e6c7920626f6f6c3b204d61727368616c4572726f7220737472696e673b20556e6d61727368616c4f6e6c7920626f6f6c3b20556e6d61727368616c4572726f7220737472696e677d", "marshalTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b56616c756520616e793b2050726566697820737472696e673b20496e64656e7420737472696e673b20457870656374584d4c20737472696e677d", "marshalIndentTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b584d4c4e616d6520656e636f64696e672f786d6c2e4e616d652022786d6c3a5c22747970652c617474725c22227d", "InvalidXMLName_Type")]
[assembly: GoDynamicTypeLift("7374727563747b584d4c4e616d6520656e636f64696e672f786d6c2e4e616d653b204120737472696e672022786d6c3a5c22783e615c22223b204220737472696e672022786d6c3a5c22783e625c22223b204320737472696e672022786d6c3a5c22737061636520783e635c22223b20433120737472696e672022786d6c3a5c2273706163653120783e635c22223b20443120737472696e672022786d6c3a5c2273706163653120783e645c22227d", "Δtypeᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b584d4c4e616d65207374727563747b7d2022786d6c3a5c22737061636520746f705c22223b204120737472696e672022786d6c3a5c22783e615c22223b204220737472696e672022786d6c3a5c22783e625c22223b204320737472696e672022786d6c3a5c22737061636520783e635c22223b20433120737472696e672022786d6c3a5c2273706163653120783e635c22223b20443120737472696e672022786d6c3a5c2273706163653120783e645c22227d", "Δtype")]
[assembly: GoDynamicTypeLift("7374727563747b584d4c4e616d65207374727563747b7d2022786d6c3a5c22746f705c22223b204220737472696e672022786d6c3a5c22737061636520783e625c22223b20423120737472696e672022786d6c3a5c2273706163653120783e625c22227d", "Δtypeᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b6465736320737472696e673b20746f6b73205b5d656e636f64696e672f786d6c2e546f6b656e3b2077616e7420737472696e673b2065727220737472696e677d", "encodeTokenTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e20737472696e673b2065727220737472696e677d", "characterTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e70757420737472696e673b20657870656374205b325d737472696e677d", "procInstTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7620616e793b206520616e797d", "badPathTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b786d6c20737472696e673b2074616220656e636f64696e672f786d6c2e5461626c6541747472733b206e7320737472696e677d", "tableAttrsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b786d6c20737472696e673b2074616220656e636f64696e672f786d6c2e5461626c65733b206e7320737472696e677d", "tablesᴛ1")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<MyAttr, global::go.encoding.xml_package.UnmarshalerAttr>(Pointer = true)]
[assembly: GoImplement<MyCharData, global::go.encoding.xml_package.Unmarshaler>(Pointer = true)]
[assembly: GoImplement<MyMarshalerAttrTest, global::go.encoding.xml_package.MarshalerAttr>(Pointer = true)]
[assembly: GoImplement<MyMarshalerTest, global::go.encoding.xml_package.Marshaler>(Pointer = true)]
[assembly: GoImplement<downCaser, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<errWriter, io_package.Writer>]
[assembly: GoImplement<limitedBytesWriter, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<mapper, global::go.encoding.xml_package.TokenReader>]
[assembly: GoImplement<tokReader, global::go.encoding.xml_package.TokenReader>]
[assembly: GoImplement<toks, global::go.encoding.xml_package.TokenReader>(Pointer = true)]
[assembly: GoImplement<toksNil, global::go.encoding.xml_package.TokenReader>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Feed))]
[assembly: GoFieldAccess(typeof(IXField))]
[assembly: GoFieldAccess(typeof(MyAttr))]
[assembly: GoFieldAccess(typeof(MyCharData))]
[assembly: GoFieldAccess(typeof(Pea))]
[assembly: GoFieldAccess(typeof(Pod))]
[assembly: GoFieldAccess(typeof(TestStructPointerMarshal_A))]
[assembly: GoFieldAccess(typeof(TestUnmarshalAttr_ParamPtr))]
[assembly: GoFieldAccess(typeof(TestUnmarshalAttr_ParamStringPtr))]
[assembly: GoFieldAccess(typeof(TestUnmarshalAttr_ParamVal))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("encoding/xml/atom_test.go", "atom_test.cs", "AAoSABRGgoKClKaC", "", "", "11=ParseTime/1/2/4,ParseTime/2/2/13,NewText/1/1/14")]
[assembly: GoPositionMap("encoding/xml/marshal_test.go", "marshal_test.cs", "AMACgAWUgoKCgtyUgqaCADJmoqaiALQBpgIA0Qe+EYKygqaSgoKCgpSClJSCgpSSgpQAEx4AJ0wADCSCgoKCgpSClIKC3pKygpSClKymgoKUspSCgsiCgoKUgpSUgtyCgoKCgpSSAA0UsoKClIKCgoKUgoLWgoKCgoKCgoKCuIKmgpSClIL4gpSCgoLogoKCgIKkgpSAgqSCuKKCgoLKooKCkoIADgySAAAUyoKClIKUgoKCAAoIAP8CxAWCgrKCgoKCgoKCpqK0lIK0grSCpIKClIKC6oKClICCtoCCtoCCAA4IgpKKgoKCgoIACwySioKCgoKmpoIABxAAChaCgqaCggAIDJKCgoCCpICCpICCpICCpICCpICCpIKUgoIACwqSgoaCABIagoKCgoKAggATIIKCgoKClIKCgsqCgpSCuAAZNoKykoKCgoKmgpS0tKSClIKAgg==", "1667-1690:1;1798-1820:1;1915-1919:1;1925-1929:1;2330-2332:1;2398-2401:1;2564-2588:1", "", "581=ifaceptr/1/1/34,Unix/1/1/38,UTC/1/1/38,ParseTime/1/1/104,Itoa/1/1/133,stringptr/1/19/745,stringptr/2/19/750,stringptr/3/19/793,stringptr/4/19/797,stringptr/5/19/802,stringptr/6/19/845,stringptr/7/19/849,stringptr/8/19/854,stringptr/9/19/897,stringptr/10/19/902,stringptr/11/19/955,stringptr/12/19/959,stringptr/13/19/994,stringptr/14/19/999,stringptr/15/19/1004,stringptr/16/19/1040,stringptr/17/19/1044,stringptr/18/19/1079,stringptr/19/19/1084")]
[assembly: GoPositionMap("encoding/xml/read_test.go", "read_test.cs", "ABIqkoKClIIAYsABAKABtAIABxCCgoKClIIAJUYABhKCgoKCABIegoKClIIADwiCAAEcgoCCpIKCgqaCgIKkgqaCgIKkgoKCAA0SACFugoKCgoKCgpSUgoKUgoIACAqCgoKClIKCggAWJAAtiAGCgoKCgoKClJSCgpSCggAICoKCgoKUgoKCpoKCpoIABxCigoKClIKUgqamlILugoKmABMUgp6CgqaCABEakoKCgoKClIKClJKCAAcSktyCgoKCAAkWkoKClIKUggBIjgGkgoCCtgAJAgASJoLKAAgCAAkC8gAYMoCCtgASJoIAOG6SgoKmABYuggA5cJKCgqYAFi6C+pKKlIIACgqCiIKCgoIACwiCgpSCgoKmhoIACA6ihIKUggAOBqaCgpSCgpQADCKykriCgoIADh6igoKUggAMBriClIKCgpSCgqaClIIABxCigoKClKSCgpS0yoKCyoKCguyigqaCgoKC", "1119-1124:1;1175-1185:1", "", "125=ParseTime/1/3/8,ParseTime/2/3/19,ParseTime/3/3/66;339=TypeFor/1/4/3,TypeFor/2/4/4,TypeFor/3/4/5,TypeFor/4/4/6;1255=Repeat/1/2/1,Repeat/2/2/2;1353=Repeat/1/2/1,Repeat/2/2/2", "", "1185:52,1186:9")]
[assembly: GoPositionMap("encoding/xml/xml_test.go", "xml_test.cs", "ABYsgoKUgoKClAAMBoKCABIusrKCoriGgpSCAAsYgoKmgpSUgoLmgoKCgoKCuIKGggAILpQAJkoALVIACBIALl6CgoIAEBwAI0iCgoIABxCygoKUpoKCpoKCgoKUlOaCgoKClIKUgoKUgpSCgsqigoKCgoKClIKCgpSUgpSUuJTGgpS0tIKCtgASJAARJIKUgoKClILKgoKUgoKClILKgoKCgpSCABQKggAAFgAMGoKCgoKmgoIAGzYAMl6CgpSClIIADRCCgoKCgoKUgpSClIKClIKCAAgIgoKClIL4goKCgoKClIKUgoKUgriC3KKCgoKClIKUgoKUggAICoKCgoKClIKC+IKCgoKClIKUgoL4goKCgoKUgoIACQiCgoKClIKClIL4goKCgpSCuIKCgoKUgviCgoKClIL4AAsehIKClIKUgoKUgsqC3IKCAAgKAA4kgqKAgqSAggAPHAAJFIKUgoKClIIACBCUgoKUgviCgpSCgpSUgtiChIKUggAUCIQAARiCgoIACQiCAAYWgoKSpgAKCoSO5oSK9oSegvaEjKaCyoKCgoKCgqaCAAkKggAFEoKCgoKCgoKUpoKClIIAEgqCAAAegoKCgoKmgpSCpoKCgpSClIKUgoKClIKUggAOCISUAAwggoKCgoKCgoIACgyCAAgYgoKCgoKCgpSmgoKUgsqCAAoagoKClNaCgoKCAA8IgoKClIKCxoKCtqaUmoKmguyC2oLWgoKCuIKClIKCgoKCgoKClIKUgpSUgIK2goKCgpSClIKUgoKUlIK4griCgAAbCIKGABIsgoKCgoKCpoKClKaCgpSCggARHoKCgoKCgoKCgoKClO6iAChSgoKCgoKCgoKClJSUgpSCgpSCgg==", "62-76:1;104-118:1;354-359:1;1218-1223:1;1249-1263:1;1294-1298:1;1355-1355:1;1360-1362:1;1423-1439:1", "", "47=End/1/2/9,End/2/2/18;124=End/1/1/2;1518=Invoke/1/10/4,Invoke/2/10/5,Invoke/3/10/6,Invoke/4/10/7,Invoke/5/10/8,Invoke/6/10/9,Invoke/7/10/10,Invoke/8/10/12,Invoke/9/10/18,Invoke/10/10/19", "", "1424:56,1425:9")]
// </GoSourcePositionMaps>

namespace go.encoding;

using static go.encoding.xml_package;
using static go.encoding.xml_internal_test_package;
using xml = go.encoding.xml_package;

[GoPackage("xml")]
public static partial class xml_internal_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoValueClone("X")] partial struct Generic<T> {}
    [GoLocalName("nested")] partial struct TestCVE202228131_nested {}
    [GoLocalName("T")] partial struct TestIssue5880_T {}
    [GoLocalName("A")] partial struct TestIssue7113_A {}
    [GoLocalName("C")] partial struct TestIssue7113_C {}
    [GoLocalName("D")] partial struct TestIssue7113_D {}
    [GoLocalName("ExampleConflict")] partial struct TestIssue8535_ExampleConflict {}
    [GoLocalName("A")] partial struct TestRace9796_A {}
    [GoLocalName("B")] partial struct TestRace9796_B {}
    [GoLocalName("A")] partial struct TestStructPointerMarshal_A {}
    [GoLocalName("C")] partial struct TestStructPointerMarshal_C {}
    [GoLocalName("ParamPtr")] partial struct TestUnmarshalAttr_ParamPtr {}
    [GoLocalName("ParamStringPtr")] partial struct TestUnmarshalAttr_ParamStringPtr {}
    [GoLocalName("ParamVal")] partial struct TestUnmarshalAttr_ParamVal {}
    [GoLocalName("T")] partial struct TestUnmarshalIntoNil_T {}
    [GoLocalName("alias")] partial struct UnmarshalXML_alias {}
    [GoLocalName("T")] partial struct encodeXMLNS1_T {}
    [GoLocalName("Test")] partial struct encodeXMLNS2_Test {}
    [GoLocalName("Test")] partial struct encodeXMLNS3_Test {}
    [GoLocalName("Test")] partial struct encodeXMLNS4_Test {}
    [GoValueClone("expect")] partial struct procInstTestsᴛ1 {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸxml() => builtin.initPackage(typeof(go.encoding.xml_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸunicodeꓸutf8() => builtin.initPackage(typeof(go.unicode.utf8_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(xml_internal_test_package.Failure)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xml_internal_testᴛFailure;
[GoMethodHost(typeof(xml_internal_test_package.MyAttr)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xml_internal_testᴛMyAttr;
[GoMethodHost(typeof(xml_internal_test_package.MyCharData)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xml_internal_testᴛMyCharData;
[GoMethodHost(typeof(xml_internal_test_package.MyMarshalerAttrTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xml_internal_testᴛMyMarshalerAttrTest;
[GoMethodHost(typeof(xml_internal_test_package.MyMarshalerTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xml_internal_testᴛMyMarshalerTest;
[GoMethodHost(typeof(xml_internal_test_package.customUnmarshalerNode)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xml_internal_testᴛcustomUnmarshalerNode;
[GoMethodHost(typeof(xml_internal_test_package.downCaser)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xml_internal_testᴛdownCaser;
[GoMethodHost(typeof(xml_internal_test_package.errWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xml_internal_testᴛerrWriter;
[GoMethodHost(typeof(xml_internal_test_package.limitedBytesWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xml_internal_testᴛlimitedBytesWriter;
[GoMethodHost(typeof(xml_internal_test_package.manualNode)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xml_internal_testᴛmanualNode;
[GoMethodHost(typeof(xml_internal_test_package.mapper)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xml_internal_testᴛmapper;
[GoMethodHost(typeof(xml_internal_test_package.rawTokenNode)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xml_internal_testᴛrawTokenNode;
[GoMethodHost(typeof(xml_internal_test_package.recursiveNode)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xml_internal_testᴛrecursiveNode;
[GoMethodHost(typeof(xml_internal_test_package.tokReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xml_internal_testᴛtokReader;
[GoMethodHost(typeof(xml_internal_test_package.toks)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xml_internal_testᴛtoks;
[GoMethodHost(typeof(xml_internal_test_package.toksNil)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xml_internal_testᴛtoksNil;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class xml_internal_testᴛFailure {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalXML(this Failure _Δp0, ж<global::go.encoding.xml_package.Decoder> _Δp1, global::go.encoding.xml_package.StartElement _Δp2) => xml_internal_test_package.UnmarshalXML⁔(_Δp0, _Δp1, _Δp2);
}
partial class xml_internal_testᴛMyAttr {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalXMLAttr(this ref MyAttr m, global::go.encoding.xml_package.Attr attr) => xml_internal_test_package.UnmarshalXMLAttr⁔(ref m, attr);
}
partial class xml_internal_testᴛMyCharData {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalXML(this ref MyCharData m, ж<global::go.encoding.xml_package.Decoder> Ꮡd, global::go.encoding.xml_package.StartElement start) => xml_internal_test_package.UnmarshalXML⁔(ref m, Ꮡd, start);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalXMLAttr(this ref MyCharData m, global::go.encoding.xml_package.Attr attr) => xml_internal_test_package.UnmarshalXMLAttr⁔(ref m, attr);
}
partial class xml_internal_testᴛMyMarshalerAttrTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (global::go.encoding.xml_package.Attr, error) MarshalXMLAttr(this ref MyMarshalerAttrTest m, global::go.encoding.xml_package.Name name) => xml_internal_test_package.MarshalXMLAttr⁔(ref m, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalXMLAttr(this ref MyMarshalerAttrTest m, global::go.encoding.xml_package.Attr attr) => xml_internal_test_package.UnmarshalXMLAttr⁔(ref m, attr);
}
partial class xml_internal_testᴛMyMarshalerTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error MarshalXML(this ref MyMarshalerTest m, ж<global::go.encoding.xml_package.Encoder> Ꮡe, global::go.encoding.xml_package.StartElement start) => xml_internal_test_package.MarshalXML⁔(ref m, Ꮡe, start);
}
partial class xml_internal_testᴛcustomUnmarshalerNode {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalXML(this ref customUnmarshalerNode e, ж<global::go.encoding.xml_package.Decoder> Ꮡd, global::go.encoding.xml_package.StartElement startʗp) => xml_internal_test_package.UnmarshalXML⁔(ref e, Ꮡd, startʗp);
}
partial class xml_internal_testᴛdownCaser {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (byte c, error err) ReadByte(this ref downCaser d) => xml_internal_test_package.ReadByte⁔(ref d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this ref downCaser d, slice<byte> p) => xml_internal_test_package.Read⁔(ref d, p);
}
partial class xml_internal_testᴛerrWriter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Write(this errWriter _, slice<byte> p) => xml_internal_test_package.Write⁔(_, p);
}
partial class xml_internal_testᴛlimitedBytesWriter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Write(this ref limitedBytesWriter lw, slice<byte> p) => xml_internal_test_package.Write⁔(ref lw, p);
}
partial class xml_internal_testᴛmanualNode {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalXML(this ref manualNode m, ж<global::go.encoding.xml_package.Decoder> Ꮡd, global::go.encoding.xml_package.StartElement start) => xml_internal_test_package.UnmarshalXML⁔(ref m, Ꮡd, start);
}
partial class xml_internal_testᴛmapper {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (Token, error) Token(this mapper m) => xml_internal_test_package.Token⁔(m);
}
partial class xml_internal_testᴛrawTokenNode {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error UnmarshalXML(this ref rawTokenNode r, ж<global::go.encoding.xml_package.Decoder> Ꮡd, global::go.encoding.xml_package.StartElement start) => xml_internal_test_package.UnmarshalXML⁔(ref r, Ꮡd, start);
}
partial class xml_internal_testᴛrecursiveNode {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnmarshalXML(this ref recursiveNode n, ж<global::go.encoding.xml_package.Decoder> Ꮡd, global::go.encoding.xml_package.StartElement startʗp) => xml_internal_test_package.UnmarshalXML⁔(ref n, Ꮡd, startʗp);
}
partial class xml_internal_testᴛtokReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (Token, error) Token(this tokReader _) => xml_internal_test_package.Token⁔(_);
}
partial class xml_internal_testᴛtoks {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (Token, error) Token(this ref toks t) => xml_internal_test_package.Token⁔(ref t);
}
partial class xml_internal_testᴛtoksNil {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (Token, error) Token(this ref toksNil t) => xml_internal_test_package.Token⁔(ref t);
}
// </MethodForwarders>
