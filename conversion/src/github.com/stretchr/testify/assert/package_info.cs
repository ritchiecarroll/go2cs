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
using http = go.net.http_package;
using time = go.time_package;
using url = go.net.url_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.stretchr.testify.assert_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b48656c70657228297d", "tHelperᴛ1")]
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e677d", "Fail_type")]
[assembly: GoDynamicTypeLift("696e746572666163657b556e777261702829205b5d6572726f727d", "unwrapAll_typeᴛ1")]
[assembly: GoDynamicTypeLift("696e746572666163657b556e777261702829206572726f727d", "unwrapAll_type")]
[assembly: GoTypeAlias("BoolAssertionFunc", "go.Funcꓸꓸꓸ<go.github.com.stretchr.testify.assert_package.TestingT, bool, object, bool>")]
[assembly: GoTypeAlias("CompareType", "go.github.com.stretchr.testify.assert_package.compareResult")]
[assembly: GoTypeAlias("ComparisonAssertionFunc", "go.Funcꓸꓸꓸ<go.github.com.stretchr.testify.assert_package.TestingT, object, object, object, bool>")]
[assembly: GoTypeAlias("ErrorAssertionFunc", "go.Funcꓸꓸꓸ<go.github.com.stretchr.testify.assert_package.TestingT, go.error, object, bool>")]
[assembly: GoTypeAlias("PanicAssertionFunc", "go.Funcꓸꓸꓸ<go.github.com.stretchr.testify.assert_package.TestingT, go.github.com.stretchr.testify.assert_package.PanicTestFunc, object, bool>")]
[assembly: GoTypeAlias("ValueAssertionFunc", "go.Funcꓸꓸꓸ<go.github.com.stretchr.testify.assert_package.TestingT, object, object, bool>")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<CollectT, TestingT>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<go.net.http.httptest_package.ResponseRecorder, go.net.http_package.ResponseWriter>(Pointer = true)]
[assembly: GoImplement<go.net.http_package.noBody, io_package.Reader>]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(CollectT))]
[assembly: GoFieldAccess(typeof(go.net.http.httptest_package.ResponseRecorder))]
[assembly: GoFieldAccess(typeof(go.net.http_package.Request))]
[assembly: GoFieldAccess(typeof(go.net.url_package.URL))]
[assembly: GoFieldAccess(typeof(time_package.Ticker))]
[assembly: GoFieldAccess(typeof(time_package.Timer))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/assert/assertion_compare.go", "assertion_compare.cs", "ABIsgoKCgoSCgoKChISChISCloKCmJSCgoKUgoKUgpSClILYgoKClIKClIKUgpSC2IKCgpSCgpSClIKUgtiCgoKUgoKUgpSClILYgoKClIKClIKUgpSC2IKCgpSCgpSClIKUgtiCgoKUgoKUgpSClILYgoKClIKClIKUgpSC2IKCgpSCgpSClIKUgtiCgoKUgoKUgpSClILYgoKClIKClIKUgpSC2IKCgpSCgpSClIKUgtiCgoKUgoKUgpSClILahIKogoKmgoKmgpSClMaEgqiCgpaCgqbGgoKClIKClIKUgpSC2gACEKKClIIAAhKigpSCAAIQooKUggACEqKClIKuooKUgoKuooKUgoKmooKmgoKCpoKCpoKmpoKCgrg=")]
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/assert/assertion_format.go", "assertion_format.cs", "AAkYooKUAAISooKUqqKClAACEKKClAACIKKClAACFKKClAACEKKClAACGqKClK6igpSuooKUqqKClAACEKKClKqigpSuooKUAAIqooKUrKKClKiigpSoooKUrKKClKqigpQAAhCigpQAAhKigpQAAhKigpQAAhKigpQAAhCigpQAAhCigpQAAhCigpQAAhCigpSsooKUrKKClKiigpSoooKUqKKClKiigpQAAhCigpQAAhCigpQAAhCigpQAAhCigpSsooKUrKKClKyigpSuooKUAAIQooKUAAISooKUrqKClK6igpSsooKUqqKClAACEqKClKqigpQAAhKigpQAAhqigpQAAhCigpQAAhKigpSsooKUqqKClKqigpSsooKUrKKClKyigpSuooKUAAISooKUAAIYooKUqKKClKyigpQAAhCigpSuooKUrqKClK6igpQAAhKigpQAAhiigpSsooKUrKKClKyigpQAAiCigpSoooKU")]
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/assert/assertion_forward.go", "assertion_forward.cs", "AAkYooKUqKKClAACEqKClAACEqKClKqigpSqooKUAAIQooKUAAIQooKUAAIgooKUAAIgooKUAAIUooKUAAIQooKUAAIQooKUAAIaooKUAAIaooKUrqKClK6igpQAAhSigpSuooKUqqKClKqigpQAAhCigpQAAhCigpSqooKUqqKClK6igpSuooKUAAIqooKUAAIqooKUrqKClKyigpSsooKUqKKClKiigpSoooKUqKKClKyigpSsooKUqqKClKqigpQAAhCigpQAAhKigpQAAhKigpQAAhCigpQAAhKigpQAAhKigpQAAhKigpQAAhKigpQAAhCigpQAAhCigpQAAhCigpQAAhCigpQAAhCigpQAAhCigpQAAhCigpQAAhCigpSsooKUrKKClKyigpSoooKUqKKClKiigpSoooKUrKKClKiigpSoooKUqKKClKiigpQAAhCigpQAAhCigpQAAhCigpQAAhCigpQAAhCigpQAAhCigpQAAhCigpQAAhCigpSsooKUrKKClKyigpSsooKUrKKClKyigpSuooKUrqKClAACEKKClAACEqKClAACEqKClAACEKKClK6igpSuooKUrqKClK6igpSsooKUrKKClKqigpSqooKUAAISooKUAAISooKUqqKClKqigpQAAhKigpQAAhKigpQAAhqigpQAAhqigpQAAhCigpQAAhCigpQAAhKigpSsooKUrKKClAACEqKClKqigpSqooKUqqKClKqigpSsooKUrKKClKyigpSsooKUrKKClKyigpSuooKUrqKClAACEqKClAACEqKClAACGKKClAACGKKClKiigpSoooKUrKKClAACEKKClAACEKKClK6igpSuooKUrKKClK6igpSuooKUrqKClK6igpQAAhKigpQAAhKigpQAAhiigpQAAhiigpSsooKUrKKClKyigpSsooKUrKKClKyigpQAAiCigpQAAiCigpSoooKUqKKClA==")]
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/assert/assertion_order.go", "assertion_order.cs", "AAgSooKCpoKUgqaCgpSCgpSClJSCpoK4AAIQooKUAAIQooKUAAIQooKUAAIQooKU")]
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/assert/assertions.go", "assertions.cs", "AC9+goKmgoKmgoKUgpSqgoKmgoKUlIKCgoKCgoKUgqamgoKCpoKClJSCgoKUgpSmgoKCgpSmAAQWgoKCqoKCpoKCgqaCgoKmhAADEIKmrIIAAhSigoKClIKUgpSClIKmlIKCgoKWgqaCgpSegqaCgoKCgrqCgoamgrqmvoKClIKUgqaigpSCgoKUlIKUroKUgoKClJSCpgAGEKKClAABEIKUlOiygpTMhqaCgqaUAAciooKCgqaCgpSsooKUlIKUgqasooKUlIKUgqamgqyigpSClKyigpSClAACFKKClIK4goKCqqqCgqaClAACEqKCpoKCpoSqAAISooKmgoSmgriugoKCpoKCqAACEoKClpSkroKEgoKUrqKCpoKCgqoAAhqigqaClIKmgpSCgoKqrKKCpoKUgqasooKUgpSogoKmgpymrKKClIKUqISCpqiCgpaYpqQAAiCigoKClKYAAhCigoKClKaqgoKClK6igpSCgqaClKyigoKUpqyigoKUpgACEqKClIK4gqasooKmgqaugoKCgpSCgoKCuIKCpoKCgoKmpoKCpgACEqKCpoKClIKmAAISooKmgoKUgqYAAhiigpSCpoKCpoKCpoKClIKClIKUgrimgoKCgpSUgoKCgpSCuAACGKKClIKmgoKmgoKmgoKUgoKUgpSCuKaCgoKClJSCgoKClIK4AAIQooKUgqaCppSCpqiigoKmrNKClIKWgoKCgoKClIKCgqaCuIKClKbGgpSCgoKUgoKUgoKClAACGqKClIKmgpSCpoKCpqiigpSCgpQABBCClIKCgrqChJyigqaCpq6igqaCgpSCpgACEKKCpoKClIKCgoKUgoKmrKKCpoKmrKKCpoKCpqyigqaCpoKCgqamgoKUlLS0tLS0tLS0tLS0tMS2rKKCpoKUgqaCpoKmgqaCgqaoooKUhqaClIKCgrioooKUhqaClIKmgoKUgqaCpt64poKCgoKUgpSClIKUgqaoooKUgpSCgpSClIKoqKKCpoKmgpSCpoKCpoKCuAACGqKCgpSmrqKCgpSmAAIQooKUgpSChIKYAAIQooKUgqaCgqaogoKClKaUpLQAAxCigqaUgqauooKUlIKmqKKClIKUqKKClIKUqqKClIKCgpSUgpSqooKUgoKUgpSqooKUgoKClJSClKqigpSCgoKUlIKUrKKClKSAgriCpoCCtgACIKKClKSAgriCpoCCtqaCgpSCgpSqgoKmgpSCpoKmlJSCtIK0grYACRSmgoKUpgAJEgAMIKKCpoKQpIKkgqSWpILEpILEgpQACRyWoriCgqiCqIKmgoK4ggACKqKCpoKUkoKilIKUgqSCpJakgsSClKSCxIKWggAFEqKCpoKQpIKkgqSWpILEpILEgpTeooKUgqaCgoKCuJQAAhCigpSCpoKCppQAAhCigpSCpoKCqJQAAhCigpSCppQACgyigpSCgpS0gramgoKmgoKCgpSCgqY=", "824-826:1;925-930:1;1284-1289:1;2013-2013:1;2110-2116:1;2112-2114:1.1;2160-2160:1", "", "156=Convert/1/1/1,Interface/1/1/1;225=isTest/2/3/1,isTest/3/3/2;319=CallerInfo/1/1/1,Join/1/1/1;467=truncatingFormat/1/2/2,truncatingFormat/2/2/2;486=truncatingFormat/1/1/2;509=truncatingFormat/2/2/1,Sprintf/2/2/1;1317=TypeOf/1/2/1,Kind/1/2/1,TypeOf/2/2/2,Kind/2/2/2;1340=TypeOf/1/2/1,Kind/1/2/1,TypeOf/2/2/2,Kind/2/2/2;1363=Interface/1/2/2,Interface/2/2/3;1491=truncatingFormat/1/1/2;1765=SplitLines/1/2/1,SplitLines/2/2/2;2026=truncatingFormat/1/2/2,truncatingFormat/2/2/2;2046=truncatingFormat/1/2/2,truncatingFormat/2/2/2;2066=truncatingFormat/1/1/2;2081=TypeOf/1/1/2,Elem/1/1/2,String/1/1/2,truncatingFormat/1/1/2", "1823:17,1917:17,1971:17", "678:42,679:9,766:51,767:9,1094:86,1095:9,1909:57,1910:13")]
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/assert/errors.go", "errors.cs", "AAYU")]
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/assert/forward_assertions.go", "forward_assertions.cs", "AAgUgg==")]
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/assert/http_assertions.go", "http_assertions.cs", "AA4agoKCgpSSggACEKKClIKCpoKCpgACEKKClIKCpoKCpgACEKKClIKCpoKCpgACEKKClIKCpoKCpqqCgoKUgoKUggACEqKClJSCgqYAAhKigpSUgoKm")]
// </GoSourcePositionMaps>

namespace go.github.com.stretchr.testify;

using static global::go.github.com.stretchr.testify.assert_package;
using http = global::go.net.http_package;
using time = global::go.time_package;
using url = global::go.net.url_package;
using ꓸꓸꓸany = variadic<any>;

[GoPackage("assert", ImportPath = "github.com/stretchr/testify/assert")]
public static partial class assert_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface Fail_type {}
    internal partial interface failNower {}
    internal partial interface tHelperᴛ1 {}
    internal partial interface unwrapAll_type {}
    internal partial interface unwrapAll_typeᴛ1 {}
    internal partial struct labeledContent {}
    public partial interface TestingT {}
    public partial struct Assertions {}
    public partial struct CollectT {}
    public partial struct compareResult {}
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
    [GoInit] internal static void initᴛᴛimportꓸbufio() => builtin.initPackage(typeof(bufio_package));
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸstretchrꓸtestifyꓸassertꓸyaml() => builtin.initPackage(typeof(global::go.github.com.stretchr.testify.assert.yaml_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸstretchrꓸtestifyꓸinternalꓸdifflib() => builtin.initPackage(typeof(global::go.github.com.stretchr.testify.@internal.difflib_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸstretchrꓸtestifyꓸinternalꓸspew() => builtin.initPackage(typeof(global::go.github.com.stretchr.testify.@internal.spew_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttp() => builtin.initPackage(typeof(net.http_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttpꓸhttptest() => builtin.initPackage(typeof(net.http.httptest_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸurl() => builtin.initPackage(typeof(net.url_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸruntimeꓸdebug() => builtin.initPackage(typeof(global::go.runtime.debug_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸunicode() => builtin.initPackage(typeof(unicode_package));
    [GoInit] internal static void initᴛᴛimportꓸunicodeꓸutf8() => builtin.initPackage(typeof(global::go.unicode.utf8_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(assert_package.Assertions)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class assertᴛAssertions;
[GoMethodHost(typeof(assert_package.CollectT)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class assertᴛCollectT;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class assertᴛAssertions {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Condition(this ref Assertions a, Comparison comp, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Condition⁔(ref a, comp, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Conditionf(this ref Assertions a, Comparison comp, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Conditionf⁔(ref a, comp, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Contains(this ref Assertions a, any s, any contains, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Contains⁔(ref a, s, contains, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Containsf(this ref Assertions a, any s, any contains, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Containsf⁔(ref a, s, contains, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool DirExists(this ref Assertions a, @string path, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.DirExists⁔(ref a, path, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool DirExistsf(this ref Assertions a, @string path, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.DirExistsf⁔(ref a, path, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool ElementsMatch(this ref Assertions a, any listA, any listB, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.ElementsMatch⁔(ref a, listA, listB, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool ElementsMatchf(this ref Assertions a, any listA, any listB, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.ElementsMatchf⁔(ref a, listA, listB, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Empty(this ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Empty⁔(ref a, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Emptyf(this ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Emptyf⁔(ref a, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Equal(this ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Equal⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool EqualError(this ref Assertions a, error theError, @string errString, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.EqualError⁔(ref a, theError, errString, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool EqualErrorf(this ref Assertions a, error theError, @string errString, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.EqualErrorf⁔(ref a, theError, errString, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool EqualExportedValues(this ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.EqualExportedValues⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool EqualExportedValuesf(this ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.EqualExportedValuesf⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool EqualValues(this ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.EqualValues⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool EqualValuesf(this ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.EqualValuesf⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Equalf(this ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Equalf⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Error(this ref Assertions a, error err, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Error⁔(ref a, err, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool ErrorAs(this ref Assertions a, error err, any target, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.ErrorAs⁔(ref a, err, target, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool ErrorAsf(this ref Assertions a, error err, any target, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.ErrorAsf⁔(ref a, err, target, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool ErrorContains(this ref Assertions a, error theError, @string contains, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.ErrorContains⁔(ref a, theError, contains, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool ErrorContainsf(this ref Assertions a, error theError, @string contains, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.ErrorContainsf⁔(ref a, theError, contains, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool ErrorIs(this ref Assertions a, error err, error target, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.ErrorIs⁔(ref a, err, target, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool ErrorIsf(this ref Assertions a, error err, error target, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.ErrorIsf⁔(ref a, err, target, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Errorf(this ref Assertions a, error err, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Errorf⁔(ref a, err, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Eventually(this ref Assertions a, Func<bool> condition, time.Duration waitFor, time.Duration tick, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Eventually⁔(ref a, condition, waitFor, tick, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool EventuallyWithT(this ref Assertions a, Action<ж<CollectT>> condition, time.Duration waitFor, time.Duration tick, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.EventuallyWithT⁔(ref a, condition, waitFor, tick, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool EventuallyWithTf(this ref Assertions a, Action<ж<CollectT>> condition, time.Duration waitFor, time.Duration tick, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.EventuallyWithTf⁔(ref a, condition, waitFor, tick, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Eventuallyf(this ref Assertions a, Func<bool> condition, time.Duration waitFor, time.Duration tick, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Eventuallyf⁔(ref a, condition, waitFor, tick, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Exactly(this ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Exactly⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Exactlyf(this ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Exactlyf⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Fail(this ref Assertions a, @string failureMessage, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Fail⁔(ref a, failureMessage, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool FailNow(this ref Assertions a, @string failureMessage, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.FailNow⁔(ref a, failureMessage, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool FailNowf(this ref Assertions a, @string failureMessage, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.FailNowf⁔(ref a, failureMessage, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Failf(this ref Assertions a, @string failureMessage, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Failf⁔(ref a, failureMessage, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool False(this ref Assertions a, bool value, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.False⁔(ref a, value, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Falsef(this ref Assertions a, bool value, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Falsef⁔(ref a, value, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool FileExists(this ref Assertions a, @string path, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.FileExists⁔(ref a, path, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool FileExistsf(this ref Assertions a, @string path, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.FileExistsf⁔(ref a, path, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Greater(this ref Assertions a, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Greater⁔(ref a, e1, e2, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool GreaterOrEqual(this ref Assertions a, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.GreaterOrEqual⁔(ref a, e1, e2, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool GreaterOrEqualf(this ref Assertions a, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.GreaterOrEqualf⁔(ref a, e1, e2, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Greaterf(this ref Assertions a, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Greaterf⁔(ref a, e1, e2, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool HTTPBodyContains(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.HTTPBodyContains⁔(ref a, handler, method, urlΔ1, values, str, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool HTTPBodyContainsf(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.HTTPBodyContainsf⁔(ref a, handler, method, urlΔ1, values, str, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool HTTPBodyNotContains(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.HTTPBodyNotContains⁔(ref a, handler, method, urlΔ1, values, str, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool HTTPBodyNotContainsf(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.HTTPBodyNotContainsf⁔(ref a, handler, method, urlΔ1, values, str, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool HTTPError(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.HTTPError⁔(ref a, handler, method, urlΔ1, values, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool HTTPErrorf(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.HTTPErrorf⁔(ref a, handler, method, urlΔ1, values, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool HTTPRedirect(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.HTTPRedirect⁔(ref a, handler, method, urlΔ1, values, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool HTTPRedirectf(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.HTTPRedirectf⁔(ref a, handler, method, urlΔ1, values, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool HTTPStatusCode(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, nint statuscode, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.HTTPStatusCode⁔(ref a, handler, method, urlΔ1, values, statuscode, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool HTTPStatusCodef(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, nint statuscode, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.HTTPStatusCodef⁔(ref a, handler, method, urlΔ1, values, statuscode, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool HTTPSuccess(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.HTTPSuccess⁔(ref a, handler, method, urlΔ1, values, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool HTTPSuccessf(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.HTTPSuccessf⁔(ref a, handler, method, urlΔ1, values, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Implements(this ref Assertions a, any interfaceObject, any @object, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Implements⁔(ref a, interfaceObject, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Implementsf(this ref Assertions a, any interfaceObject, any @object, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Implementsf⁔(ref a, interfaceObject, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool InDelta(this ref Assertions a, any expected, any actual, float64 delta, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.InDelta⁔(ref a, expected, actual, delta, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool InDeltaMapValues(this ref Assertions a, any expected, any actual, float64 delta, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.InDeltaMapValues⁔(ref a, expected, actual, delta, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool InDeltaMapValuesf(this ref Assertions a, any expected, any actual, float64 delta, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.InDeltaMapValuesf⁔(ref a, expected, actual, delta, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool InDeltaSlice(this ref Assertions a, any expected, any actual, float64 delta, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.InDeltaSlice⁔(ref a, expected, actual, delta, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool InDeltaSlicef(this ref Assertions a, any expected, any actual, float64 delta, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.InDeltaSlicef⁔(ref a, expected, actual, delta, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool InDeltaf(this ref Assertions a, any expected, any actual, float64 delta, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.InDeltaf⁔(ref a, expected, actual, delta, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool InEpsilon(this ref Assertions a, any expected, any actual, float64 epsilon, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.InEpsilon⁔(ref a, expected, actual, epsilon, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool InEpsilonSlice(this ref Assertions a, any expected, any actual, float64 epsilon, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.InEpsilonSlice⁔(ref a, expected, actual, epsilon, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool InEpsilonSlicef(this ref Assertions a, any expected, any actual, float64 epsilon, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.InEpsilonSlicef⁔(ref a, expected, actual, epsilon, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool InEpsilonf(this ref Assertions a, any expected, any actual, float64 epsilon, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.InEpsilonf⁔(ref a, expected, actual, epsilon, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool IsDecreasing(this ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.IsDecreasing⁔(ref a, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool IsDecreasingf(this ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.IsDecreasingf⁔(ref a, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool IsIncreasing(this ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.IsIncreasing⁔(ref a, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool IsIncreasingf(this ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.IsIncreasingf⁔(ref a, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool IsNonDecreasing(this ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.IsNonDecreasing⁔(ref a, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool IsNonDecreasingf(this ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.IsNonDecreasingf⁔(ref a, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool IsNonIncreasing(this ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.IsNonIncreasing⁔(ref a, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool IsNonIncreasingf(this ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.IsNonIncreasingf⁔(ref a, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool IsNotType(this ref Assertions a, any theType, any @object, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.IsNotType⁔(ref a, theType, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool IsNotTypef(this ref Assertions a, any theType, any @object, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.IsNotTypef⁔(ref a, theType, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool IsType(this ref Assertions a, any expectedType, any @object, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.IsType⁔(ref a, expectedType, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool IsTypef(this ref Assertions a, any expectedType, any @object, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.IsTypef⁔(ref a, expectedType, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool JSONEq(this ref Assertions a, @string expected, @string actual, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.JSONEq⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool JSONEqf(this ref Assertions a, @string expected, @string actual, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.JSONEqf⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Len(this ref Assertions a, any @object, nint length, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Len⁔(ref a, @object, length, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Lenf(this ref Assertions a, any @object, nint length, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Lenf⁔(ref a, @object, length, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Less(this ref Assertions a, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Less⁔(ref a, e1, e2, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool LessOrEqual(this ref Assertions a, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.LessOrEqual⁔(ref a, e1, e2, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool LessOrEqualf(this ref Assertions a, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.LessOrEqualf⁔(ref a, e1, e2, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Lessf(this ref Assertions a, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Lessf⁔(ref a, e1, e2, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Negative(this ref Assertions a, any e, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Negative⁔(ref a, e, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Negativef(this ref Assertions a, any e, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Negativef⁔(ref a, e, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Never(this ref Assertions a, Func<bool> condition, time.Duration waitFor, time.Duration tick, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Never⁔(ref a, condition, waitFor, tick, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Neverf(this ref Assertions a, Func<bool> condition, time.Duration waitFor, time.Duration tick, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Neverf⁔(ref a, condition, waitFor, tick, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Nil(this ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Nil⁔(ref a, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Nilf(this ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Nilf⁔(ref a, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NoDirExists(this ref Assertions a, @string path, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.NoDirExists⁔(ref a, path, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NoDirExistsf(this ref Assertions a, @string path, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.NoDirExistsf⁔(ref a, path, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NoError(this ref Assertions a, error err, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.NoError⁔(ref a, err, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NoErrorf(this ref Assertions a, error err, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.NoErrorf⁔(ref a, err, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NoFileExists(this ref Assertions a, @string path, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.NoFileExists⁔(ref a, path, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NoFileExistsf(this ref Assertions a, @string path, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.NoFileExistsf⁔(ref a, path, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotContains(this ref Assertions a, any s, any contains, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.NotContains⁔(ref a, s, contains, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotContainsf(this ref Assertions a, any s, any contains, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.NotContainsf⁔(ref a, s, contains, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotElementsMatch(this ref Assertions a, any listA, any listB, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.NotElementsMatch⁔(ref a, listA, listB, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotElementsMatchf(this ref Assertions a, any listA, any listB, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.NotElementsMatchf⁔(ref a, listA, listB, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotEmpty(this ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.NotEmpty⁔(ref a, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotEmptyf(this ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.NotEmptyf⁔(ref a, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotEqual(this ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.NotEqual⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotEqualValues(this ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.NotEqualValues⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotEqualValuesf(this ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.NotEqualValuesf⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotEqualf(this ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.NotEqualf⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotErrorAs(this ref Assertions a, error err, any target, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.NotErrorAs⁔(ref a, err, target, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotErrorAsf(this ref Assertions a, error err, any target, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.NotErrorAsf⁔(ref a, err, target, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotErrorIs(this ref Assertions a, error err, error target, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.NotErrorIs⁔(ref a, err, target, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotErrorIsf(this ref Assertions a, error err, error target, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.NotErrorIsf⁔(ref a, err, target, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotImplements(this ref Assertions a, any interfaceObject, any @object, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.NotImplements⁔(ref a, interfaceObject, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotImplementsf(this ref Assertions a, any interfaceObject, any @object, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.NotImplementsf⁔(ref a, interfaceObject, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotNil(this ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.NotNil⁔(ref a, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotNilf(this ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.NotNilf⁔(ref a, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotPanics(this ref Assertions a, PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.NotPanics⁔(ref a, f, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotPanicsf(this ref Assertions a, PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.NotPanicsf⁔(ref a, f, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotRegexp(this ref Assertions a, any rx, any str, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.NotRegexp⁔(ref a, rx, str, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotRegexpf(this ref Assertions a, any rx, any str, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.NotRegexpf⁔(ref a, rx, str, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotSame(this ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.NotSame⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotSamef(this ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.NotSamef⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotSubset(this ref Assertions a, any list, any subset, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.NotSubset⁔(ref a, list, subset, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotSubsetf(this ref Assertions a, any list, any subset, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.NotSubsetf⁔(ref a, list, subset, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotZero(this ref Assertions a, any i, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.NotZero⁔(ref a, i, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool NotZerof(this ref Assertions a, any i, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.NotZerof⁔(ref a, i, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Panics(this ref Assertions a, PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Panics⁔(ref a, f, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool PanicsWithError(this ref Assertions a, @string errString, PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.PanicsWithError⁔(ref a, errString, f, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool PanicsWithErrorf(this ref Assertions a, @string errString, PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.PanicsWithErrorf⁔(ref a, errString, f, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool PanicsWithValue(this ref Assertions a, any expected, PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.PanicsWithValue⁔(ref a, expected, f, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool PanicsWithValuef(this ref Assertions a, any expected, PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.PanicsWithValuef⁔(ref a, expected, f, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Panicsf(this ref Assertions a, PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Panicsf⁔(ref a, f, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Positive(this ref Assertions a, any e, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Positive⁔(ref a, e, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Positivef(this ref Assertions a, any e, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Positivef⁔(ref a, e, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Regexp(this ref Assertions a, any rx, any str, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Regexp⁔(ref a, rx, str, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Regexpf(this ref Assertions a, any rx, any str, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Regexpf⁔(ref a, rx, str, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Same(this ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Same⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Samef(this ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Samef⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Subset(this ref Assertions a, any list, any subset, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Subset⁔(ref a, list, subset, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Subsetf(this ref Assertions a, any list, any subset, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Subsetf⁔(ref a, list, subset, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool True(this ref Assertions a, bool value, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.True⁔(ref a, value, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Truef(this ref Assertions a, bool value, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Truef⁔(ref a, value, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool WithinDuration(this ref Assertions a, time.Time expected, time.Time actual, time.Duration delta, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.WithinDuration⁔(ref a, expected, actual, delta, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool WithinDurationf(this ref Assertions a, time.Time expected, time.Time actual, time.Duration delta, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.WithinDurationf⁔(ref a, expected, actual, delta, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool WithinRange(this ref Assertions a, time.Time actual, time.Time start, time.Time end, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.WithinRange⁔(ref a, actual, start, end, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool WithinRangef(this ref Assertions a, time.Time actual, time.Time start, time.Time end, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.WithinRangef⁔(ref a, actual, start, end, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool YAMLEq(this ref Assertions a, @string expected, @string actual, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.YAMLEq⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool YAMLEqf(this ref Assertions a, @string expected, @string actual, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.YAMLEqf⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Zero(this ref Assertions a, any i, params ꓸꓸꓸany msgAndArgsʗp) => assert_package.Zero⁔(ref a, i, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Zerof(this ref Assertions a, any i, @string msg, params ꓸꓸꓸany argsʗp) => assert_package.Zerof⁔(ref a, i, msg, argsʗp);
}
partial class assertᴛCollectT {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Helper(this CollectT _) => assert_package.Helper⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Errorf(this ref CollectT c, @string format, params ꓸꓸꓸany argsʗp) => assert_package.Errorf⁔(ref c, format, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void FailNow(this ref CollectT c) => assert_package.FailNow⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Reset(this ref CollectT _) => assert_package.Reset⁔(ref _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Copy(this ref CollectT _Δp0, TestingT _Δp1) => assert_package.Copy⁔(ref _Δp0, _Δp1);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void fail(this ref CollectT c) => assert_package.fail⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool failed(this ref CollectT c) => assert_package.failed⁔(ref c);
}
// </MethodForwarders>
