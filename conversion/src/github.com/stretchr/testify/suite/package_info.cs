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
using require = go.github.com.stretchr.testify.require_package;
using testing = go.testing_package;
using Δassert = go.github.com.stretchr.testify.assert_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.stretchr.testify.suite_package;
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
[assembly: GoDynamicTypeLift("7374727563747b6e616d6520737472696e673b2072756e2066756e632874202a74657374696e672e54297d", "testᴛ1")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<Suite, TestingSuite>(Pointer = true)]
[assembly: GoImplement<testing_package.T, go.github.com.stretchr.testify.assert_package.TestingT>(Pointer = true)]
[assembly: GoImplement<testing_package.T, go.github.com.stretchr.testify.require_package.TestingT>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Suite))]
[assembly: GoFieldAccess(typeof(SuiteInformation))]
[assembly: GoFieldAccess(typeof(TestInformation))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/suite/stats.go", "stats.cs", "ABEkgsqigpTsooKUkqaCgoK4", "", "", "30=Now/1/1/2")]
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/suite/suite.go", "suite.cs", "ABYmAAkgooKCqLKCgoKCgpiCqKKCgoKUAAIYooKCgpSmooKCgpSCgoKCAAMQgpSSgpSUgqaAgraCAAcUopSClIKCpoKClIKCgoKCgriClIKWgpaCtsyU1oKCgrKUlKSCpoKmgqaUgpSCpoKUpoKmgraCppKCpoKSuILEgoKCpoI=", "105-120:1;169-174:1;180-213:2;184-201:2.1;230-239:3", "", "164=NumIn/1/1/2,NumOut/1/1/2", "", "183:53,184:21,232:39,233:9")]
// </GoSourcePositionMaps>

namespace go.github.com.stretchr.testify;

using static global::go.github.com.stretchr.testify.suite_package;
using require = global::go.github.com.stretchr.testify.require_package;
using testing = global::go.testing_package;
using Δassert = global::go.github.com.stretchr.testify.assert_package;

[GoPackage("suite", ImportPath = "github.com/stretchr/testify/suite")]
public static partial class suite_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct testᴛ1 {}
    public partial interface AfterTest {}
    public partial interface BeforeTest {}
    public partial interface SetupAllSuite {}
    public partial interface SetupSubTest {}
    public partial interface SetupTestSuite {}
    public partial interface TearDownAllSuite {}
    public partial interface TearDownSubTest {}
    public partial interface TearDownTestSuite {}
    public partial interface TestingSuite {}
    public partial interface WithStats {}
    [GoBoxViews] public partial struct Suite {}
    public partial struct SuiteInformation {}
    public partial struct TestInformation {}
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
    [GoInit] internal static void initᴛᴛimportꓸflag() => builtin.initPackage(typeof(flag_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸstretchrꓸtestifyꓸassert() => builtin.initPackage(typeof(global::go.github.com.stretchr.testify.assert_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸstretchrꓸtestifyꓸrequire() => builtin.initPackage(typeof(global::go.github.com.stretchr.testify.require_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸruntimeꓸdebug() => builtin.initPackage(typeof(runtime.debug_package));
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
[GoMethodHost(typeof(suite_package.Suite)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class suiteᴛSuite;
[GoMethodHost(typeof(suite_package.SuiteInformation)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class suiteᴛSuiteInformation;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class suiteᴛSuite {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<testing.T> T(this ж<Suite> Ꮡsuite) => suite_package.T⁔(Ꮡsuite);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetT(this ж<Suite> Ꮡsuite, ж<testing.T> Ꮡt) => suite_package.SetT⁔(Ꮡsuite, Ꮡt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetS(this ref Suite suite, TestingSuite s) => suite_package.SetS⁔(ref suite, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<require.Assertions> Require(this ж<Suite> Ꮡsuite) => suite_package.Require⁔(Ꮡsuite);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Δassert.Assertions> Assert(this ж<Suite> Ꮡsuite) => suite_package.Assert⁔(Ꮡsuite);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Run(this ж<Suite> Ꮡsuite, @string name, Action subtest) => suite_package.Run⁔(Ꮡsuite, name, subtest);
}
partial class suiteᴛSuiteInformation {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void start(this ж<SuiteInformation> Ꮡs, @string testName) => suite_package.start⁔(Ꮡs, testName);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void end(this ж<SuiteInformation> Ꮡs, @string testName, bool passed) => suite_package.end⁔(Ꮡs, testName, passed);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Passed(this ref SuiteInformation s) => suite_package.Passed⁔(ref s);
}
// </MethodForwarders>
