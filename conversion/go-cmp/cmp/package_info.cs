// go2cs code converter defines `global using` statements here for imported type
// aliases as package references are encountered via `import' statements. Exported
// type aliases that need a `global using` declaration will be loaded from the
// referenced package by parsing its 'package_info.cs' source file and reading its
// defined `GoTypeAlias` attributes.

// Package name separator "dot" used in imported type aliases is extended Unicode
// character '\uA4F8' which is a valid character in a C# identifier name. This is
// used to simulate Go's package level type aliases since C# does not yet support
// importing type aliases at a namespace level.

// <ImportedTypeAliases>
using diff = go.github.com.google.go_cmp.cmp.@internal.diff_package;
using reflect = go.reflect_package;
using value = go.github.com.google.go_cmp.cmp.@internal.value_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.google.go_cmp.cmp_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// For encountered type alias declarations, e.g., `type Table = map[string]int`,
// go2cs code converter will generate a `global using` statement for the alias in
// the converted source, e.g.: `global using Table = go.map<go.@string, nint>;`.
// Although scope of `global using` is available to all files in the project, all
// converted Go code for the project targets the same package, so `global using`
// statements will effectively have package level scope.

// Additionally, `GoTypeAlias` attributes will be generated here for exported type
// aliases. This allows the type alias to be imported and used from other packages
// when referenced.

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("6769746875622e636f6d2f676f6f676c652f676f2d636d702f636d702e66696c7465726564", "processOption_filtered")]
[assembly: GoDynamicTypeLift("696e746572666163657b506f705374657028293b205075736853746570286769746875622e636f6d2f676f6f676c652f676f2d636d702f636d702e5061746853746570293b205265706f7274286769746875622e636f6d2f676f6f676c652f676f2d636d702f636d702e526573756c74297d", "Reporter_r")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<Indirect, PathStep>(Pointer = true)]
[assembly: GoImplement<Indirect, PathStep>]
[assembly: GoImplement<MapIndex, PathStep>(Pointer = true)]
[assembly: GoImplement<MapIndex, PathStep>]
[assembly: GoImplement<Options, Option>(Pointer = true)]
[assembly: GoImplement<Options, applicableOption>]
[assembly: GoImplement<Reporter_r, reporterIface>]
[assembly: GoImplement<SliceIndex, PathStep>(Pointer = true)]
[assembly: GoImplement<SliceIndex, PathStep>]
[assembly: GoImplement<StructField, PathStep>(Pointer = true)]
[assembly: GoImplement<StructField, PathStep>]
[assembly: GoImplement<Transform, PathStep>(Pointer = true)]
[assembly: GoImplement<Transform, PathStep>]
[assembly: GoImplement<TypeAssertion, PathStep>(Pointer = true)]
[assembly: GoImplement<TypeAssertion, PathStep>]
[assembly: GoImplement<commentString, fmt_package.Stringer>]
[assembly: GoImplement<comparer, Option>(Pointer = true)]
[assembly: GoImplement<comparer, applicableOption>(Pointer = true)]
[assembly: GoImplement<defaultReporter, reporterIface>(Pointer = true)]
[assembly: GoImplement<diffStats, fmt_package.Stringer>]
[assembly: GoImplement<exporter, Option>]
[assembly: GoImplement<ignore, applicableOption>]
[assembly: GoImplement<indirect, PathStep>]
[assembly: GoImplement<mapIndex, PathStep>]
[assembly: GoImplement<pathFilter, Option>(Pointer = true)]
[assembly: GoImplement<pathFilter, Option>]
[assembly: GoImplement<pathStep, PathStep>(Pointer = true)]
[assembly: GoImplement<pathStep, PathStep>]
[assembly: GoImplement<reporter, Option>]
[assembly: GoImplement<reporter, reporterIface>(Promoted = true)]
[assembly: GoImplement<sliceIndex, PathStep>]
[assembly: GoImplement<structField, PathStep>]
[assembly: GoImplement<textLine, textNode>]
[assembly: GoImplement<textList, textNode>]
[assembly: GoImplement<textWrap, textNode>(Pointer = true)]
[assembly: GoImplement<transform, PathStep>]
[assembly: GoImplement<transformer, Option>(Pointer = true)]
[assembly: GoImplement<transformer, applicableOption>(Pointer = true)]
[assembly: GoImplement<typeAssertion, PathStep>]
[assembly: GoImplement<validator, applicableOption>]
[assembly: GoImplement<valuesFilter, Option>(Pointer = true)]
[assembly: GoImplement<valuesFilter, Option>]
// </InterfaceImplementations>

// <ImplicitConversions>
[assembly: GoImplicitConv<indentMode, repeatCount>(Inverted = true, ValueType = "nint")]
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(comparer))]
[assembly: GoFieldAccess(typeof(diffStats))]
[assembly: GoFieldAccess(typeof(state))]
[assembly: GoFieldAccess(typeof(textWrap))]
[assembly: GoFieldAccess(typeof(transformer))]
[assembly: GoFieldAccess(typeof(valueNode))]
[assembly: GoFieldAccess(typeof(valuesFilter))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/compare.go", "compare.cs", "ABK+AaKCggACIqKagoKClKaCgoKCgpSqgoKYgoKCgoKClIKCgqamAA0whIKCguaCxoLGiJS0tMTOrIKCgoKCgqakgoLCgqSWgoKAgrKCgpS4gqiCqJS0tLS0tLS0tLS0tLS0tJSkgoKUpoSCgqaCgqaigqyCgoKChoKUlKaCgq6CgoKCgpSmooKSgpSClKKClIKCgoKCgoKCgoKCmIiCgpSCgpSUgoKCgpS44oKCggACIoKigpSUgpSUAAIUgoKCgoKUlIKCgpSoyoKCgpS0tLSUgrSCtIKC6qKCgqiCgpSYgoKCgoIAAB6ClJSUooKCqIKClJSCgpSigoKUgoKClKaCgoKClIKmggAHGKKCgpSClJaCgoKCgoKClKaCgoKCAAcmgoKCgpSCrIKClIKC", "368-371:1;440-452:1;479-481:2", "", "", "169:35,270:25,288:29,451:27,478:27", "302:47,303:9")]
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/export.go", "export.cs", "AAskgoKKgpSU")]
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/options.go", "options.cs", "ACNyAAMWooKkpNSUAAgI+KaygoKCgpSCpqKCgpQAAhqCgpSClAAIEqKClKaCAAIigoKClIKCgpSUAAkUooKUgpSmgqzYgpKgot6CgpSClJSkgoKogoKCgISCgoKYgoKCgoKogoKUpKbMAAEugoKClIKCgpSClIKClAAJFJSygoKCgqaClKaigoKCgqaCAAIegoKClIKClAAIEpSigpSmooKmggACOILKgq6igoKCgpSUAAgYgqqCqIKogqiCABIqAAAwAAsUgqyCpKSkzIKClLS0xLY=", "235-240:1;439-439:1", "", "215=Out/1/2/1,PkgPath/1/1/1,Out/2/2/2,Name/1/1/2")]
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/path.go", "path.cs", "ABp8goKCgoKWgqaCrIIAAhCCgpSClAACEqKCgoKmAAIQsoKCgoKClJSCkpS0tLSCgpSCtIKCpJSClAAHEIKCgoKUgoKUABAogrKCqIKCgpSUlpgAChaCgoKUpqamyoKClAACGAAJEoKClgAIEIKCAAgQgoIACRSCgpaWmAAGSIKCAAIUooKCgoKCgpSCgqiCgqiCgg==")]
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/report.go", "report.cs", "AA0ugoKCpoKUgqyCgoKUgoKCpoKC")]
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/report_compare.go", "report_compare.cs", "ACJwgoKUgoKUgoKClIKUpKQABhCCgoKUgoKUqrKCgoKqgqaCgqqCgoKWgoKCgoKClLqCgoKCgoKClIKUgpSkpKTagoKCkLiCgoKUgKSCtoKUgoK2gpSCgrS0xLikgoKUgoK0goK0goK2goKClJSolIKCgoKCqIKClLS0tIKogoKClJSCtoKU1riCgoKCgqKCgqiEgoKCgpSUgoKUlIKogoKSlIKCgoKmgoKSlIKogpSCkrSCgoKCgpSCkpSCksaCksaClIKUgoKmmIKCgoKCgoKCgoKmpoKCguyqooKCgoKUlIKktLS0tMY=", "166-166:1;212-212:1;216-216:2;220-220:3;411-417:1", "", "", "", "146:64,147:13")]
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/report_references.go", "report_references.cs", "ABIsgoKClIKUzKKClIKUlLS0tIKmooKigqaCpoIADh6ilKSkpLaCgoKUlIKCgoKUroKCgoKUtILckoKClMTsgqiCgq6CkoKUlIKUxIKCloLqgv6CgoKCgpSClIKCgoKU5oKCgoKCgoKCgoKClIKClKSCgpSCgpSU1MQAChCCgtqCpoKClII=", "116-126:1;130-139:2;157-162:3;189-193:4")]
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/report_reflect.go", "report_reflect.cs", "ABMogoKCAAk4hJSUgsakgsaogoaUxqyCgoS0goLKgoKCpoKClKqigpSWgpKClIKQuIaCgpSAkpSCtIKkgoLMgpKCuKSkpKSClKSkpKS0pIKCgoKClIKCgpSCgpSCgpSClKSCqIKCgoKCgqikgoKClIKCgoKUgqaCgoKUpIKogoKUlIKCgpSCgoKClIKCpoKCpIKogoKClJqClKKCgqSCmKTIgoKCgoKsgoKCgoaClIKCgoKCgoKUlIKogpSqgoKCgoKCgoKCgqiGgoKqhoKUqIKClLS0tLS0tLS0", "127-127:1;136-147:2;138-138:2.1;156-160:3;217-217:4;329-331:1;383-385:1", "", "119=Invoke/1/1/11", "", "111:65,112:13,121:75,122:21,144:61,145:9")]
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/report_slices.go", "report_slices.cs", "ABQsopSkpKSkpAACEqiCgoKCqMjKqIKqgsaogqyigoKCgoKogoKClIK0oraCgoK0goKCgoKUgoKUgqaCgoKYgoKCpoaCgoKCgrqCgpimgpYAASiCgoKCgqKCgoKCgpSUhoKUgrSCtIKUgpSCgpSUgIKkgoKClILKgrTOpoIABBC2goKUgoIABBCCgpSUtLS0xsaCgpS0tLTGgsyChoKUlJSCgsaCgsaqgoKCgqamqIaogoKCgoKUopSmgoKCgqaCgoKCooKCqISCgoKUgpSCqIKCgpSCkpKogoKSgpKUgpSUAAIeooKCgoKUlIKUtLS0xgACRoKCgoKCgoKCgoKCgqaUAAI2goKEgoKCqIKCgoKUgpSAgoaCmIKogpSGgpiCzoKCpIKU", "142-144:1;145-147:2;166-169:3;200-205:4;206-208:5;256-259:6;268-276:7;300-316:8;361-363:1;364-366:2;368-379:3;455-461:1;582-584:1;598-600:2", "", "159=ValueOf/1/2/1,ValueOf/2/2/1;236=ValueOf/1/2/1,ValueOf/2/2/1;245=ValueOf/1/2/1,ValueOf/2/2/1;283=Elem/1/1/1,Kind/1/1/1,String/1/1/1", "", "513:83,514:29,524:83,525:29")]
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/report_text.go", "report_text.cs", "ABQk3IyElLS0yJS0tMbKgoKUABJWgpSCgpSUgoKCgoKCgpSigoKCgoKUlIKCgoIACySCgoKClJSUgviigoKClIKCpqaCgoKUgoKCppSmgqaCloKCgoKUgoKUgoKUgpSCqoKUgpSmgpSCqJSCAAMQgoKCgoKmgoKCgoKCkqaCgoKUgpSCgqiCgoKClJSCgpSUgraUpoiCgoKCgpSUgpSmgpQABBCCloKUgoKUlIKUgpSCAAsYgoKmgqaCgoKCgoKCAAIQooKCgoKCgpSogoKCgrqApKSk/A==", "240-243:1;244-244:2;247-250:3;251-251:4;268-274:5")]
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/report_value.go", "report_value.cs", "AB9qsqKClILUgrSCxIK0grSCgoLEpKaClIKUgpSmlIKUgpSmooKUgoKCgoKCgoKU")]
// </GoSourcePositionMaps>

namespace go.github.com.google.go_cmp;

using static go.github.com.google.go_cmp.cmp_package;
using diff = go.github.com.google.go_cmp.cmp.@internal.diff_package;
using reflect = go.reflect_package;
using value = go.github.com.google.go_cmp.cmp.@internal.value_package;

[GoPackage("cmp", ImportPath = "github.com/google/go-cmp/cmp")]
public static partial class cmp_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface coreOption {}
    [GoLocalName("filtered")] internal partial interface processOption_filtered {}
    internal partial interface reporterIface {}
    internal partial struct commentString {}
    internal partial struct comparer {}
    internal partial struct core {}
    internal partial struct defaultReporter {}
    internal partial struct diffStats {}
    internal partial struct dynChecker {}
    internal partial struct formatOptions {}
    internal partial struct formatValueOptions {}
    internal partial struct ignore {}
    internal partial struct indirect {}
    internal partial struct leafReference {}
    internal partial struct mapIndex {}
    internal partial struct pathFilter {}
    internal partial struct pathStep {}
    internal partial struct pointerPath {}
    internal partial struct pointerReferences {}
    internal partial struct recChecker {}
    internal partial struct repeatCount {}
    internal partial struct reporter {}
    internal partial struct resultFlags {}
    internal partial struct sliceIndex {}
    internal partial struct structField {}
    internal partial struct textLine {}
    internal partial struct textList {}
    internal partial struct textRecord {}
    internal partial struct textWrap {}
    internal partial struct transform {}
    internal partial struct transformer {}
    internal partial struct trunkReference {}
    [GoValueClone("pp")] internal partial struct trunkReferences {}
    internal partial struct typeAssertion {}
    internal partial struct validator {}
    internal partial struct valuesFilter {}
    public partial interface Option {}
    public partial interface PathStep {}
    public partial interface Reporter_r {}
    public partial interface applicableOption {}
    public partial interface textNode {}
    public partial struct Indirect {}
    public partial struct MapIndex {}
    public partial struct Options {}
    public partial struct Path {}
    public partial struct Result {}
    public partial struct SliceIndex {}
    public partial struct StructField {}
    public partial struct Transform {}
    public partial struct TypeAssertion {}
    public partial struct diffMode {}
    public partial struct indentMode {}
    public partial struct reportRecord {}
    [GoBoxViews] public partial struct state {}
    public partial struct typeMode {}
    public partial struct valueNode {}
    // </TypeAccessibility>

    // This package initializes from ᴛᴛinit (package_init.cs). A program's entry point runs
    // it before main; with no Go main to do that (a library used from C#, a test host), this runs it.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛpackage() => builtin.initLibrary(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸgoogleꓸgo_cmpꓸcmpꓸinternalꓸdiff() => builtin.initPackage(typeof(go.github.com.google.go_cmp.cmp.@internal.diff_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸgoogleꓸgo_cmpꓸcmpꓸinternalꓸfunction() => builtin.initPackage(typeof(go.github.com.google.go_cmp.cmp.@internal.function_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸgoogleꓸgo_cmpꓸcmpꓸinternalꓸvalue() => builtin.initPackage(typeof(go.github.com.google.go_cmp.cmp.@internal.value_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(go.math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸunicode() => builtin.initPackage(typeof(unicode_package));
    [GoInit] internal static void initᴛᴛimportꓸunicodeꓸutf8() => builtin.initPackage(typeof(go.unicode.utf8_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(cmp_package.Indirect)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛIndirect;
[GoMethodHost(typeof(cmp_package.MapIndex)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛMapIndex;
[GoMethodHost(typeof(cmp_package.Options)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛOptions;
[GoMethodHost(typeof(cmp_package.Path)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛPath;
[GoMethodHost(typeof(cmp_package.Result)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛResult;
[GoMethodHost(typeof(cmp_package.SliceIndex)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛSliceIndex;
[GoMethodHost(typeof(cmp_package.StructField)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛStructField;
[GoMethodHost(typeof(cmp_package.Transform)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛTransform;
[GoMethodHost(typeof(cmp_package.TypeAssertion)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛTypeAssertion;
[GoMethodHost(typeof(cmp_package.commentString)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛcommentString;
[GoMethodHost(typeof(cmp_package.comparer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛcomparer;
[GoMethodHost(typeof(cmp_package.core)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛcore;
[GoMethodHost(typeof(cmp_package.defaultReporter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛdefaultReporter;
[GoMethodHost(typeof(cmp_package.diffStats)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛdiffStats;
[GoMethodHost(typeof(cmp_package.dynChecker)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛdynChecker;
[GoMethodHost(typeof(cmp_package.exporter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛexporter;
[GoMethodHost(typeof(cmp_package.formatOptions)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛformatOptions;
[GoMethodHost(typeof(cmp_package.ignore)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛignore;
[GoMethodHost(typeof(cmp_package.indentMode)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛindentMode;
[GoMethodHost(typeof(cmp_package.pathFilter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛpathFilter;
[GoMethodHost(typeof(cmp_package.pathStep)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛpathStep;
[GoMethodHost(typeof(cmp_package.pointerPath)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛpointerPath;
[GoMethodHost(typeof(cmp_package.pointerReferences)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛpointerReferences;
[GoMethodHost(typeof(cmp_package.recChecker)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛrecChecker;
[GoMethodHost(typeof(cmp_package.repeatCount)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛrepeatCount;
[GoMethodHost(typeof(cmp_package.reporter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛreporter;
[GoMethodHost(typeof(cmp_package.state)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛstate;
[GoMethodHost(typeof(cmp_package.textLine)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛtextLine;
[GoMethodHost(typeof(cmp_package.textList)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛtextList;
[GoMethodHost(typeof(cmp_package.textWrap)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛtextWrap;
[GoMethodHost(typeof(cmp_package.transformer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛtransformer;
[GoMethodHost(typeof(cmp_package.validator)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛvalidator;
[GoMethodHost(typeof(cmp_package.valueNode)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛvalueNode;
[GoMethodHost(typeof(cmp_package.valuesFilter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpᴛvaluesFilter;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class cmpᴛIndirect {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static reflect.Type Type(this Indirect @in) => cmp_package.Type⁔(@in);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (reflect.Value vx, reflect.Value vy) Values(this Indirect @in) => cmp_package.Values⁔(@in);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Indirect @in) => cmp_package.String⁔(@in);
}
partial class cmpᴛMapIndex {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static reflect.Type Type(this MapIndex mi) => cmp_package.Type⁔(mi);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (reflect.Value vx, reflect.Value vy) Values(this MapIndex mi) => cmp_package.Values⁔(mi);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this MapIndex mi) => cmp_package.String⁔(mi);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static reflect.Value Key(this MapIndex mi) => cmp_package.Key⁔(mi);
}
partial class cmpᴛOptions {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static applicableOption /*out*/ filter(this Options opts, ж<state> Ꮡs, reflect.Type t, reflect.Value vx, reflect.Value vy) => cmp_package.filter⁔(opts, Ꮡs, t, vx, vy);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void apply(this Options opts, ж<state> Ꮡs, reflect.Value _Δp2, reflect.Value _Δp3) => cmp_package.apply⁔(opts, Ꮡs, _Δp2, _Δp3);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Options opts) => cmp_package.String⁔(opts);
}
partial class cmpᴛPath {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void push(this ref Path pa, PathStep s) => cmp_package.push⁔(ref pa, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void pop(this ref Path pa) => cmp_package.pop⁔(ref pa);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static PathStep Last(this Path pa) => cmp_package.Last⁔(pa);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static PathStep Index(this Path pa, nint i) => cmp_package.Index⁔(pa, i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Path pa) => cmp_package.String⁔(pa);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string GoString(this Path pa) => cmp_package.GoString⁔(pa);
}
partial class cmpᴛResult {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Equal(this Result r) => cmp_package.Equal⁔(r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool ByIgnore(this Result r) => cmp_package.ByIgnore⁔(r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool ByMethod(this Result r) => cmp_package.ByMethod⁔(r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool ByFunc(this Result r) => cmp_package.ByFunc⁔(r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool ByCycle(this Result r) => cmp_package.ByCycle⁔(r);
}
partial class cmpᴛSliceIndex {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static reflect.Type Type(this SliceIndex si) => cmp_package.Type⁔(si);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (reflect.Value vx, reflect.Value vy) Values(this SliceIndex si) => cmp_package.Values⁔(si);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this SliceIndex si) => cmp_package.String⁔(si);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Key(this SliceIndex si) => cmp_package.Key⁔(si);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint ix, nint iy) SplitKeys(this SliceIndex si) => cmp_package.SplitKeys⁔(si);
}
partial class cmpᴛStructField {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static reflect.Type Type(this StructField sf) => cmp_package.Type⁔(sf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (reflect.Value vx, reflect.Value vy) Values(this StructField sf) => cmp_package.Values⁔(sf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this StructField sf) => cmp_package.String⁔(sf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this StructField sf) => cmp_package.Name⁔(sf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Index(this StructField sf) => cmp_package.Index⁔(sf);
}
partial class cmpᴛTransform {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static reflect.Type Type(this Transform tf) => cmp_package.Type⁔(tf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (reflect.Value vx, reflect.Value vy) Values(this Transform tf) => cmp_package.Values⁔(tf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Transform tf) => cmp_package.String⁔(tf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this Transform tf) => cmp_package.Name⁔(tf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static reflect.Value Func(this Transform tf) => cmp_package.Func⁔(tf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Option Option(this Transform tf) => cmp_package.Option⁔(tf);
}
partial class cmpᴛTypeAssertion {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static reflect.Type Type(this TypeAssertion ta) => cmp_package.Type⁔(ta);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (reflect.Value vx, reflect.Value vy) Values(this TypeAssertion ta) => cmp_package.Values⁔(ta);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this TypeAssertion ta) => cmp_package.String⁔(ta);
}
partial class cmpᴛcommentString {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this commentString s) => cmp_package.String⁔(s);
}
partial class cmpᴛcomparer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool isFiltered(this ref comparer cm) => cmp_package.isFiltered⁔(ref cm);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static applicableOption filter(this ж<comparer> Ꮡcm, ж<state> _Δp1, reflect.Type t, reflect.Value _Δp3, reflect.Value _Δp4) => cmp_package.filter⁔(Ꮡcm, _Δp1, t, _Δp3, _Δp4);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void apply(this ref comparer cm, ж<state> Ꮡs, reflect.Value vx, reflect.Value vy) => cmp_package.apply⁔(ref cm, Ꮡs, vx, vy);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this comparer cm) => cmp_package.String⁔(cm);
}
partial class cmpᴛcore {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void isCore(this core _) => cmp_package.isCore⁔(_);
}
partial class cmpᴛdefaultReporter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void PushStep(this ref defaultReporter r, PathStep ps) => cmp_package.PushStep⁔(ref r, ps);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Report(this ref defaultReporter r, Result rs) => cmp_package.Report⁔(ref r, rs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void PopStep(this ref defaultReporter r) => cmp_package.PopStep⁔(ref r);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string String(this ref defaultReporter r) => cmp_package.String⁔(ref r);
}
partial class cmpᴛdiffStats {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool IsZero(this diffStats s) => cmp_package.IsZero⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint NumDiff(this diffStats s) => cmp_package.NumDiff⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static diffStats Append(this diffStats s, diffStats ds) => cmp_package.Append⁔(s, ds);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this diffStats s) => cmp_package.String⁔(s);
}
partial class cmpᴛdynChecker {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Next(this ref dynChecker dc) => cmp_package.Next⁔(ref dc);
}
partial class cmpᴛexporter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static applicableOption filter(this exporter _Δp0, ж<state> _Δp1, reflect.Type _Δp2, reflect.Value _Δp3, reflect.Value _Δp4) => cmp_package.filter⁔(_Δp0, _Δp1, _Δp2, _Δp3, _Δp4);
}
partial class cmpᴛformatOptions {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static formatOptions WithDiffMode(this formatOptions opts, diffMode d) => cmp_package.WithDiffMode⁔(opts, d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static formatOptions WithTypeMode(this formatOptions opts, typeMode t) => cmp_package.WithTypeMode⁔(opts, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static formatOptions WithVerbosity(this formatOptions opts, nint level) => cmp_package.WithVerbosity⁔(opts, level);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nuint verbosity(this formatOptions opts) => cmp_package.verbosity⁔(opts);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static textNode /*out*/ FormatDiff(this formatOptions opts, ж<valueNode> Ꮡv, ж<pointerReferences> Ꮡptrs) => cmp_package.FormatDiff⁔(opts, Ꮡv, Ꮡptrs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static textNode formatDiffList(this formatOptions opts, slice<reportRecord> recs, reflect.Kind k, ж<pointerReferences> Ꮡptrs) => cmp_package.formatDiffList⁔(opts, recs, k, Ꮡptrs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static textNode FormatType(this formatOptions opts, reflect.Type t, textNode s) => cmp_package.FormatType⁔(opts, t, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static textNode /*out*/ FormatValue(this formatOptions opts, reflect.Value v, reflect.Kind parentKind, ж<pointerReferences> Ꮡptrs) => cmp_package.FormatValue⁔(opts, v, parentKind, Ꮡptrs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static textNode formatString(this formatOptions opts, @string prefix, @string s) => cmp_package.formatString⁔(opts, prefix, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool CanFormatDiffSlice(this formatOptions opts, ж<valueNode> Ꮡv) => cmp_package.CanFormatDiffSlice⁔(opts, Ꮡv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static textNode FormatDiffSlice(this formatOptions opts, ж<valueNode> Ꮡv) => cmp_package.FormatDiffSlice⁔(opts, Ꮡv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static textList /*list*/ formatDiffSlice(this formatOptions opts, reflect.Value vx, reflect.Value vy, nint chunkSize, @string name, Func<reflect.Value, diffMode, textRecord> makeRec) => cmp_package.formatDiffSlice⁔(opts, vx, vy, chunkSize, name, makeRec);
}
partial class cmpᴛignore {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool isFiltered(this ignore _) => cmp_package.isFiltered⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static applicableOption filter(this ignore _Δp0, ж<state> _Δp1, reflect.Type _Δp2, reflect.Value _Δp3, reflect.Value _Δp4) => cmp_package.filter⁔(_Δp0, _Δp1, _Δp2, _Δp3, _Δp4);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void apply(this ignore _Δp0, ж<state> Ꮡs, reflect.Value _Δp2, reflect.Value _Δp3) => cmp_package.apply⁔(_Δp0, Ꮡs, _Δp2, _Δp3);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ignore _) => cmp_package.String⁔(_);
}
partial class cmpᴛindentMode {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<byte> appendIndent(this indentMode n, slice<byte> b, diffMode d) => cmp_package.appendIndent⁔(n, b, d);
}
partial class cmpᴛpathFilter {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static applicableOption filter(this pathFilter f, ж<state> Ꮡs, reflect.Type t, reflect.Value vx, reflect.Value vy) => cmp_package.filter⁔(f, Ꮡs, t, vx, vy);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this pathFilter f) => cmp_package.String⁔(f);
}
partial class cmpᴛpathStep {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Type Type(this pathStep ps) => cmp_package.Type⁔(ps);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (reflect.Value vx, reflect.Value vy) Values(this pathStep ps) => cmp_package.Values⁔(ps);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this pathStep ps) => cmp_package.String⁔(ps);
}
partial class cmpᴛpointerPath {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Init(this ref pointerPath p) => cmp_package.Init⁔(ref p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (bool equal, bool visited) Push(this pointerPath p, reflect.Value vx, reflect.Value vy) => cmp_package.Push⁔(p, vx, vy);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Pop(this pointerPath p, reflect.Value vx, reflect.Value vy) => cmp_package.Pop⁔(p, vx, vy);
}
partial class cmpᴛpointerReferences {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static /*[2]*/ array<value.Pointer> /*pp*/ PushPair(this ref pointerReferences ps, reflect.Value vx, reflect.Value vy, diffMode d, bool deref) => cmp_package.PushPair⁔(ref ps, vx, vy, d, deref);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (value.Pointer p, bool seen) Push(this ref pointerReferences ps, reflect.Value v) => cmp_package.Push⁔(ref ps, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Pop(this ref pointerReferences ps) => cmp_package.Pop⁔(ref ps);
}
partial class cmpᴛrecChecker {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Check(this ref recChecker rc, Path p) => cmp_package.Check⁔(ref rc, p);
}
partial class cmpᴛrepeatCount {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<byte> appendChar(this repeatCount n, slice<byte> b, byte c) => cmp_package.appendChar⁔(n, b, c);
}
partial class cmpᴛreporter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static applicableOption filter(this reporter _Δp0, ж<state> _Δp1, reflect.Type _Δp2, reflect.Value _Δp3, reflect.Value _Δp4) => cmp_package.filter⁔(_Δp0, _Δp1, _Δp2, _Δp3, _Δp4);
}
partial class cmpᴛstate {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void processOption(this ref state s, Option opt) => cmp_package.processOption⁔(ref s, opt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static diff.Result statelessCompare(this ж<state> Ꮡs, PathStep step) => cmp_package.statelessCompare⁔(Ꮡs, step);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void compareAny(this ж<state> Ꮡs, PathStep step) => cmp_package.compareAny⁔(Ꮡs, step);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static bool tryOptions(this ж<state> Ꮡs, reflect.Type t, reflect.Value vx, reflect.Value vy) => cmp_package.tryOptions⁔(Ꮡs, t, vx, vy);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static bool tryMethod(this ref state s, reflect.Type t, reflect.Value vx, reflect.Value vy) => cmp_package.tryMethod⁔(ref s, t, vx, vy);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static reflect.Value callTRFunc(this ж<state> Ꮡs, reflect.Value f, reflect.Value v, Transform step) => cmp_package.callTRFunc⁔(Ꮡs, f, v, step);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static bool callTTBFunc(this ref state s, reflect.Value f, reflect.Value x, reflect.Value y) => cmp_package.callTTBFunc⁔(ref s, f, x, y);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void compareStruct(this ж<state> Ꮡs, reflect.Type t, reflect.Value vx, reflect.Value vy) => cmp_package.compareStruct⁔(Ꮡs, t, vx, vy);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void compareSlice(this ж<state> Ꮡs, reflect.Type t, reflect.Value vx, reflect.Value vy) => cmp_package.compareSlice⁔(Ꮡs, t, vx, vy);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void compareMap(this ж<state> Ꮡs, reflect.Type t, reflect.Value vx, reflect.Value vy) => cmp_package.compareMap⁔(Ꮡs, t, vx, vy);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void comparePtr(this ж<state> Ꮡs, reflect.Type t, reflect.Value vx, reflect.Value vy) => cmp_package.comparePtr⁔(Ꮡs, t, vx, vy);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void compareInterface(this ж<state> Ꮡs, reflect.Type t, reflect.Value vx, reflect.Value vy) => cmp_package.compareInterface⁔(Ꮡs, t, vx, vy);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void report(this ref state s, bool eq, resultFlags rf) => cmp_package.report⁔(ref s, eq, rf);
}
partial class cmpᴛtextLine {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this textLine s) => cmp_package.Len⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Equal(this textLine s1, textNode s2) => cmp_package.Equal⁔(s1, s2);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this textLine s) => cmp_package.String⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, textNode) formatCompactTo(this textLine s, slice<byte> b, diffMode d) => cmp_package.formatCompactTo⁔(s, b, d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<byte> formatExpandedTo(this textLine s, slice<byte> b, diffMode _Δp2, indentMode _Δp3) => cmp_package.formatExpandedTo⁔(s, b, _Δp2, _Δp3);
}
partial class cmpᴛtextList {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void AppendEllipsis(this ref textList s, diffStats ds) => cmp_package.AppendEllipsis⁔(ref s, ds);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint /*n*/ Len(this textList s) => cmp_package.Len⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Equal(this textList s1, textNode s2) => cmp_package.Equal⁔(s1, s2);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string String(this textList s) => cmp_package.String⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, textNode) formatCompactTo(this textList s, slice<byte> b, diffMode d) => cmp_package.formatCompactTo⁔(s, b, d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<byte> formatExpandedTo(this textList s, slice<byte> b, diffMode d, indentMode n) => cmp_package.formatExpandedTo⁔(s, b, d, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<repeatCount> alignLens(this textList s, Func<textRecord, bool> skipFunc, Func<textRecord, nint> lenFunc) => cmp_package.alignLens⁔(s, skipFunc, lenFunc);
}
partial class cmpᴛtextWrap {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static nint Len(this ref textWrap s) => cmp_package.Len⁔(ref s);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static bool Equal(this ref textWrap s1, textNode s2) => cmp_package.Equal⁔(ref s1, s2);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string String(this ж<textWrap> Ꮡs) => cmp_package.String⁔(Ꮡs);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (slice<byte>, textNode) formatCompactTo(this ж<textWrap> Ꮡs, slice<byte> b, diffMode d) => cmp_package.formatCompactTo⁔(Ꮡs, b, d);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static slice<byte> formatExpandedTo(this ref textWrap s, slice<byte> b, diffMode d, indentMode n) => cmp_package.formatExpandedTo⁔(ref s, b, d, n);
}
partial class cmpᴛtransformer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool isFiltered(this ref transformer tr) => cmp_package.isFiltered⁔(ref tr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static applicableOption filter(this ж<transformer> Ꮡtr, ж<state> Ꮡs, reflect.Type t, reflect.Value _Δp3, reflect.Value _Δp4) => cmp_package.filter⁔(Ꮡtr, Ꮡs, t, _Δp3, _Δp4);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void apply(this ж<transformer> Ꮡtr, ж<state> Ꮡs, reflect.Value vx, reflect.Value vy) => cmp_package.apply⁔(Ꮡtr, Ꮡs, vx, vy);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this transformer tr) => cmp_package.String⁔(tr);
}
partial class cmpᴛvalidator {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static applicableOption filter(this validator _Δp0, ж<state> _Δp1, reflect.Type _Δp2, reflect.Value vx, reflect.Value vy) => cmp_package.filter⁔(_Δp0, _Δp1, _Δp2, vx, vy);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void apply(this validator _Δp0, ж<state> Ꮡs, reflect.Value vx, reflect.Value vy) => cmp_package.apply⁔(_Δp0, Ꮡs, vx, vy);
}
partial class cmpᴛvalueNode {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<valueNode> /*child*/ PushStep(this ж<valueNode> Ꮡparent, PathStep ps) => cmp_package.PushStep⁔(Ꮡparent, ps);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Report(this ref valueNode r, Result rs) => cmp_package.Report⁔(ref r, rs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<valueNode> /*parent*/ PopStep(this ref valueNode child) => cmp_package.PopStep⁔(ref child);
}
partial class cmpᴛvaluesFilter {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static applicableOption filter(this valuesFilter f, ж<state> Ꮡs, reflect.Type t, reflect.Value vx, reflect.Value vy) => cmp_package.filter⁔(f, Ꮡs, t, vx, vy);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this valuesFilter f) => cmp_package.String⁔(f);
}
// </MethodForwarders>
