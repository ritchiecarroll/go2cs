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
using objx = go.github.com.stretchr.objx_package;
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.stretchr.testify.mock_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b536b6970706564282920626f6f6c7d", "AssertExpectations_type")]
[assembly: GoTypeAlias("AnythingOfTypeArgument", "go.github.com.stretchr.testify.mock_package.anythingOfTypeArgument")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Call))]
[assembly: GoFieldAccess(typeof(FunctionalOptionsArgument))]
[assembly: GoFieldAccess(typeof(IsTypeArgument))]
[assembly: GoFieldAccess(typeof(Mock))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/mock/mock.go", "mock.cs", "ABosABh6ggAMGoKmgqyygpSUrLKClJSsgqyCrqKCgoKuooKCgqyigoKCAAIWooKCgqqigoKCAAIWogACGqKUgoK4gpSWgoKCgoKEpoKWlIKCygACFLKClIKCuIIAAhaiggALPIKqgoKmAAIWooKCgpqygpSClIKCnLKCgriClIKCrqKUgoKCgoKC3AAIEoKClIKmgpSCpoKUpqKUgoSCyoLKpqKCgoKCgoKUlKaupIKClIqClIKCrrKElISCgr6ClIIABhC4woCCgsaClIKU/oKCgpSWopaClKaCgoKCpoKClIKmgoKUAAYeooKUgoKCgpaCgqbqooKUgqaCgpaCgoKCgriCpqaigqSCpLiigpSCgoKCgqaqwoKUgoKCgoKUgqamqrKClIKCgqaqsoKUgpSCgpSClIKUgqaogoKUgoKmpoKChJSEvKaCpoIACFSCAAYqggAGFIKCgqYAAhKiAAgYgoKClLaCgoKUpoKUgoKUpoIAAh6ClIKUgpSCpqiCgpSoooKCpt6GgpSCgqaCkpSCgpSCpoKClIKmgJKCkoKCpoKCgpSCppaEgsaCgoLGgoKmgoKClISWguqEloL+gqaqooKolIKogpQAAhCyhIKClIKEgoKCgpSmqoKCgoKUqoKCgoKClIKUqoKCgoKUqoKClKaCgpSCgpSmgoKmgoK4qoKCpoKUgqaCpoKUAAkUpgALFvKClIKCgoKClIKCgoKCpoKCgqaCgoKCpoKUgoKCgqaCgoKmgpSCgoKCyqaCpoKCgpSCpqaCgpQ=", "535-543:1;992-999:1;993-997:1.1", "", "189=callString/1/1/1;404=callString/1/2/1,callString/2/2/2,diffArguments/1/1/3,TrimSpace/1/1/4,CallerInfo/1/1/5;423=callString/1/2/1,Invoke/1/1/10,callString/2/2/11;588=Sprintf/1/1/1;591=Join/1/1/1,Sprintf/1/1/1;607=Sprintf/1/1/1;818=Invoke/1/1/7;1015=SplitLines/1/2/1,SplitLines/2/2/2", "", "820:68,821:25")]
// </GoSourcePositionMaps>

namespace go.github.com.stretchr.testify;

using static global::go.github.com.stretchr.testify.mock_package;
using objx = global::go.github.com.stretchr.objx_package;
using time = global::go.time_package;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸжCall = variadic<ж<mock_package.Call>>;

[GoPackage("mock", ImportPath = "github.com/stretchr/testify/mock")]
public static partial class mock_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface AssertExpectations_type {}
    internal partial interface assertExpectationiser {}
    internal partial interface tHelper {}
    internal partial struct matchCandidate {}
    public partial interface TestingT {}
    public partial struct Arguments {}
    public partial struct Call {}
    public partial struct FunctionalOptionsArgument {}
    public partial struct IsTypeArgument {}
    [GoBoxViews] public partial struct Mock {}
    public partial struct anythingOfTypeArgument {}
    public partial struct argumentMatcher {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸstretchrꓸobjx() => builtin.initPackage(typeof(global::go.github.com.stretchr.objx_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸstretchrꓸtestifyꓸassert() => builtin.initPackage(typeof(global::go.github.com.stretchr.testify.assert_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸstretchrꓸtestifyꓸinternalꓸdifflib() => builtin.initPackage(typeof(global::go.github.com.stretchr.testify.@internal.difflib_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸstretchrꓸtestifyꓸinternalꓸspew() => builtin.initPackage(typeof(global::go.github.com.stretchr.testify.@internal.spew_package));
    [GoInit] internal static void initᴛᴛimportꓸpath() => builtin.initPackage(typeof(path_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(mock_package.Arguments)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mockᴛArguments;
[GoMethodHost(typeof(mock_package.Call)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mockᴛCall;
[GoMethodHost(typeof(mock_package.FunctionalOptionsArgument)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mockᴛFunctionalOptionsArgument;
[GoMethodHost(typeof(mock_package.Mock)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mockᴛMock;
[GoMethodHost(typeof(mock_package.argumentMatcher)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mockᴛargumentMatcher;
[GoMethodHost(typeof(mock_package.matchCandidate)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mockᴛmatchCandidate;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mockᴛArguments {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static any Get(this Arguments args, nint index) => mock_package.Get⁔(args, index);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Is(this Arguments args, params ꓸꓸꓸany objectsʗp) => mock_package.Is⁔(args, objectsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, nint) Diff(this Arguments args, slice<any> objects) => mock_package.Diff⁔(args, objects);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Assert(this Arguments args, TestingT t, params ꓸꓸꓸany objectsʗp) => mock_package.Assert⁔(args, t, objectsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Arguments args, params ꓸꓸꓸnint indexOrNilʗp) => mock_package.String⁔(args, indexOrNilʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Int(this Arguments args, nint index) => mock_package.Int⁔(args, index);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Error(this Arguments args, nint index) => mock_package.Error⁔(args, index);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Bool(this Arguments args, nint index) => mock_package.Bool⁔(args, index);
}
partial class mockᴛCall {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void @lock(this ref Call c) => mock_package.lock⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void unlock(this ref Call c) => mock_package.unlock⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Call> Return(this ж<Call> Ꮡc, params ꓸꓸꓸany returnArgumentsʗp) => mock_package.Return⁔(Ꮡc, returnArgumentsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Call> Panic(this ж<Call> Ꮡc, @string msgʗp) => mock_package.Panic⁔(Ꮡc, msgʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Call> Once(this ж<Call> Ꮡc) => mock_package.Once⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Call> Twice(this ж<Call> Ꮡc) => mock_package.Twice⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Call> Times(this ж<Call> Ꮡc, nint i) => mock_package.Times⁔(Ꮡc, i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Call> WaitUntil(this ж<Call> Ꮡc, /*<-*/channel<time.Time> w) => mock_package.WaitUntil⁔(Ꮡc, w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Call> After(this ж<Call> Ꮡc, time.Duration d) => mock_package.After⁔(Ꮡc, d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Call> Run(this ж<Call> Ꮡc, Action<Arguments> fn) => mock_package.Run⁔(Ꮡc, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Call> Maybe(this ж<Call> Ꮡc) => mock_package.Maybe⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static ж<Call> On(this ref Call c, @string methodName, params ꓸꓸꓸany argumentsʗp) => mock_package.On⁔(ref c, methodName, argumentsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Call> Unset(this ж<Call> Ꮡc) => mock_package.Unset⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Call> NotBefore(this ж<Call> Ꮡc, params ꓸꓸꓸжCall callsʗp) => mock_package.NotBefore⁔(Ꮡc, callsʗp);
}
partial class mockᴛFunctionalOptionsArgument {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string String(this ref FunctionalOptionsArgument f) => mock_package.String⁔(ref f);
}
partial class mockᴛMock {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ж<Mock> Ꮡm) => mock_package.String⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static objx.Map TestData(this ref Mock m) => mock_package.TestData⁔(ref m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Test(this ж<Mock> Ꮡm, TestingT t) => mock_package.Test⁔(Ꮡm, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void fail(this ж<Mock> Ꮡm, @string format, params ꓸꓸꓸany argsʗp) => mock_package.fail⁔(Ꮡm, format, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Call> On(this ж<Mock> Ꮡm, @string methodName, params ꓸꓸꓸany argumentsʗp) => mock_package.On⁔(Ꮡm, methodName, argumentsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, ж<Call>) findExpectedCall(this ref Mock m, @string method, params ꓸꓸꓸany argumentsʗp) => mock_package.findExpectedCall⁔(ref m, method, argumentsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<Call>, @string) findClosestCall(this ref Mock m, @string method, params ꓸꓸꓸany argumentsʗp) => mock_package.findClosestCall⁔(ref m, method, argumentsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static Arguments Called(this ж<Mock> Ꮡm, params ꓸꓸꓸany argumentsʗp) => mock_package.Called⁔(Ꮡm, argumentsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Arguments MethodCalled(this ж<Mock> Ꮡm, @string methodName, params ꓸꓸꓸany argumentsʗp) => mock_package.MethodCalled⁔(Ꮡm, methodName, argumentsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool AssertExpectations(this ж<Mock> Ꮡm, TestingT t) => mock_package.AssertExpectations⁔(Ꮡm, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (bool, @string) checkExpectation(this ref Mock m, ж<Call> Ꮡcall) => mock_package.checkExpectation⁔(ref m, Ꮡcall);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool AssertNumberOfCalls(this ж<Mock> Ꮡm, TestingT t, @string methodName, nint expectedCalls) => mock_package.AssertNumberOfCalls⁔(Ꮡm, t, methodName, expectedCalls);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool AssertCalled(this ж<Mock> Ꮡm, TestingT t, @string methodName, params ꓸꓸꓸany argumentsʗp) => mock_package.AssertCalled⁔(Ꮡm, t, methodName, argumentsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool AssertNotCalled(this ж<Mock> Ꮡm, TestingT t, @string methodName, params ꓸꓸꓸany argumentsʗp) => mock_package.AssertNotCalled⁔(Ꮡm, t, methodName, argumentsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsMethodCallable(this ж<Mock> Ꮡm, TestingT t, @string methodName, params ꓸꓸꓸany argumentsʗp) => mock_package.IsMethodCallable⁔(Ꮡm, t, methodName, argumentsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool methodWasCalled(this ref Mock m, @string methodName, slice<any> expected) => mock_package.methodWasCalled⁔(ref m, methodName, expected);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<ж<Call>> expectedCalls(this ref Mock m) => mock_package.expectedCalls⁔(ref m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<Call> calls(this ref Mock m) => mock_package.calls⁔(ref m);
}
partial class mockᴛargumentMatcher {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Matches(this argumentMatcher f, any argument) => mock_package.Matches⁔(f, argument);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string String(this argumentMatcher f) => mock_package.String⁔(f);
}
partial class mockᴛmatchCandidate {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool isBetterMatchThan(this matchCandidate c, matchCandidate other) => mock_package.isBetterMatchThan⁔(c, other);
}
// </MethodForwarders>
