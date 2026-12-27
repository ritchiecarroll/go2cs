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
using Δassert = go.github.com.stretchr.testify.assert_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.stretchr.testify.require_package;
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
[assembly: GoTypeAlias("BoolAssertionFunc", "go.Actionꓸꓸꓸ<go.github.com.stretchr.testify.require_package.TestingT, bool, object>")]
[assembly: GoTypeAlias("ComparisonAssertionFunc", "go.Actionꓸꓸꓸ<go.github.com.stretchr.testify.require_package.TestingT, object, object, object>")]
[assembly: GoTypeAlias("ErrorAssertionFunc", "go.Actionꓸꓸꓸ<go.github.com.stretchr.testify.require_package.TestingT, go.error, object>")]
[assembly: GoTypeAlias("ValueAssertionFunc", "go.Actionꓸꓸꓸ<go.github.com.stretchr.testify.require_package.TestingT, object, object>")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<TestingT, go.github.com.stretchr.testify.assert_package.TestingT>]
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
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/require/forward_requirements.go", "forward_requirements.cs", "AAgUgg==")]
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/require/require.go", "require.cs", "AAoaooKUgpSoooKUgpQAAhKigpSClAACEqKClIKUqqKClIKUqqKClIKUAAIQooKUgpQAAhCigpSClAACIKKClIKUAAIgooKUgpQAAhSigpSClAACEKKClIKUAAIQooKUgpQAAhqigpSClAACGqKClIKUrqKClIKUrqKClIKUAAIUooKUgpSuooKUgpSqooKUgpSqooKUgpQAAhCigpSClAACEKKClIKUqqKClIKUqqKClIKUrqKClIKUrqKClIKUAAIqooKUgpQAAiqigpSClK6igpSClKyigpSClKyigpSClKiigpSClKiigpSClKiigpSClKiigpSClKyigpSClKyigpSClKqigpSClKqigpSClAACEKKClIKUAAISooKUgpQAAhKigpSClAACEKKClIKUrqKClIKUrqKClIKUrqKClIKUrqKClIKUrKKClIKUrKKClIKUrKKClIKUrKKClIKUrKKClIKUrKKClIKUrKKClIKUrKKClIKUrKKClIKUrKKClIKUrKKClIKUqKKClIKUqKKClIKUqKKClIKUqKKClIKUrKKClIKUqKKClIKUqKKClIKUqKKClIKUqKKClIKUAAIQooKUgpQAAhCigpSClAACEKKClIKUAAIQooKUgpQAAhCigpSClAACEKKClIKUAAIQooKUgpQAAhCigpSClKyigpSClKyigpSClKyigpSClKyigpSClKyigpSClKyigpSClK6igpSClK6igpSClAACEKKClIKUAAISooKUgpQAAhKigpSClAACEKKClIKUrqKClIKUrqKClIKUrqKClIKUrqKClIKUrKKClIKUrKKClIKUqqKClIKUqqKClIKUAAIQooKUgpQAAhCigpSClKqigpSClKqigpSClAACEqKClIKUAAISooKUgpQAAhqigpSClAACGqKClIKUrqKClIKUrqKClIKUAAISooKUgpSsooKUgpSsooKUgpQAAhKigpSClKqigpSClKqigpSClKqigpSClKqigpSClKyigpSClKyigpSClKyigpSClKyigpSClKyigpSClKyigpSClK6igpSClK6igpSClAACEqKClIKUAAISooKUgpQAAhiigpSClAACGKKClIKUqKKClIKUqKKClIKUrKKClIKUAAIQooKUgpQAAhCigpSClK6igpSClK6igpSClKyigpSClK6igpSClK6igpSClK6igpSClK6igpSClAACEqKClIKUAAISooKUgpQAAhiigpSClAACGKKClIKUrKKClIKUrKKClIKUrKKClIKUrKKClIKUrKKClIKUrKKClIKUAAIgooKUgpQAAiCigpSClKiigpSClKiigpSClA==")]
[assembly: GoPositionMap("github.com/stretchr/testify@v1.12.1/require/require_forward.go", "require_forward.cs", "AAoaooKUqKKClAACEqKClAACEqKClKqigpSqooKUAAIQooKUAAIQooKUAAIgooKUAAIgooKUAAIUooKUAAIQooKUAAIQooKUAAIaooKUAAIaooKUrqKClK6igpQAAhSigpSuooKUqqKClKqigpQAAhCigpQAAhCigpSqooKUqqKClK6igpSuooKUAAIqooKUAAIqooKUrqKClKyigpSsooKUqKKClKiigpSoooKUqKKClKyigpSsooKUqqKClKqigpQAAhCigpQAAhKigpQAAhKigpQAAhCigpSuooKUrqKClK6igpSuooKUrKKClKyigpSsooKUrKKClKyigpSsooKUrKKClKyigpSsooKUrKKClKyigpSoooKUqKKClKiigpSoooKUrKKClKiigpSoooKUqKKClKiigpQAAhCigpQAAhCigpQAAhCigpQAAhCigpQAAhCigpQAAhCigpQAAhCigpQAAhCigpSsooKUrKKClKyigpSsooKUrKKClKyigpSuooKUrqKClAACEKKClAACEqKClAACEqKClAACEKKClK6igpSuooKUrqKClK6igpSsooKUrKKClKqigpSqooKUAAIQooKUAAIQooKUqqKClKqigpQAAhKigpQAAhKigpQAAhqigpQAAhqigpSuooKUrqKClAACEqKClKyigpSsooKUAAISooKUqqKClKqigpSqooKUqqKClKyigpSsooKUrKKClKyigpSsooKUrKKClK6igpSuooKUAAISooKUAAISooKUAAIYooKUAAIYooKUqKKClKiigpSsooKUAAIQooKUAAIQooKUrqKClK6igpSsooKUrqKClK6igpSuooKUrqKClAACEqKClAACEqKClAACGKKClAACGKKClKyigpSsooKUrKKClKyigpSsooKUrKKClAACIKKClAACIKKClKiigpSoooKU")]
// </GoSourcePositionMaps>

namespace go.github.com.stretchr.testify;

using static global::go.github.com.stretchr.testify.require_package;
using http = global::go.net.http_package;
using time = global::go.time_package;
using url = global::go.net.url_package;
using Δassert = global::go.github.com.stretchr.testify.assert_package;
using ꓸꓸꓸany = variadic<any>;

[GoPackage("require", ImportPath = "github.com/stretchr/testify/require")]
public static partial class require_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface tHelperᴛ1 {}
    public partial interface TestingT {}
    public partial struct Assertions {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸstretchrꓸtestifyꓸassert() => builtin.initPackage(typeof(global::go.github.com.stretchr.testify.assert_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttp() => builtin.initPackage(typeof(net.http_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸurl() => builtin.initPackage(typeof(net.url_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(require_package.Assertions)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class requireᴛAssertions;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class requireᴛAssertions {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Condition(this ref Assertions a, Δassert.Comparison comp, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Condition⁔(ref a, comp, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Conditionf(this ref Assertions a, Δassert.Comparison comp, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Conditionf⁔(ref a, comp, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Contains(this ref Assertions a, any s, any contains, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Contains⁔(ref a, s, contains, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Containsf(this ref Assertions a, any s, any contains, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Containsf⁔(ref a, s, contains, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void DirExists(this ref Assertions a, @string path, params ꓸꓸꓸany msgAndArgsʗp) => require_package.DirExists⁔(ref a, path, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void DirExistsf(this ref Assertions a, @string path, @string msg, params ꓸꓸꓸany argsʗp) => require_package.DirExistsf⁔(ref a, path, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void ElementsMatch(this ref Assertions a, any listA, any listB, params ꓸꓸꓸany msgAndArgsʗp) => require_package.ElementsMatch⁔(ref a, listA, listB, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void ElementsMatchf(this ref Assertions a, any listA, any listB, @string msg, params ꓸꓸꓸany argsʗp) => require_package.ElementsMatchf⁔(ref a, listA, listB, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Empty(this ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Empty⁔(ref a, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Emptyf(this ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Emptyf⁔(ref a, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Equal(this ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Equal⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void EqualError(this ref Assertions a, error theError, @string errString, params ꓸꓸꓸany msgAndArgsʗp) => require_package.EqualError⁔(ref a, theError, errString, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void EqualErrorf(this ref Assertions a, error theError, @string errString, @string msg, params ꓸꓸꓸany argsʗp) => require_package.EqualErrorf⁔(ref a, theError, errString, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void EqualExportedValues(this ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) => require_package.EqualExportedValues⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void EqualExportedValuesf(this ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) => require_package.EqualExportedValuesf⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void EqualValues(this ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) => require_package.EqualValues⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void EqualValuesf(this ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) => require_package.EqualValuesf⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Equalf(this ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Equalf⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Error(this ref Assertions a, error err, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Error⁔(ref a, err, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void ErrorAs(this ref Assertions a, error err, any target, params ꓸꓸꓸany msgAndArgsʗp) => require_package.ErrorAs⁔(ref a, err, target, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void ErrorAsf(this ref Assertions a, error err, any target, @string msg, params ꓸꓸꓸany argsʗp) => require_package.ErrorAsf⁔(ref a, err, target, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void ErrorContains(this ref Assertions a, error theError, @string contains, params ꓸꓸꓸany msgAndArgsʗp) => require_package.ErrorContains⁔(ref a, theError, contains, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void ErrorContainsf(this ref Assertions a, error theError, @string contains, @string msg, params ꓸꓸꓸany argsʗp) => require_package.ErrorContainsf⁔(ref a, theError, contains, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void ErrorIs(this ref Assertions a, error err, error target, params ꓸꓸꓸany msgAndArgsʗp) => require_package.ErrorIs⁔(ref a, err, target, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void ErrorIsf(this ref Assertions a, error err, error target, @string msg, params ꓸꓸꓸany argsʗp) => require_package.ErrorIsf⁔(ref a, err, target, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Errorf(this ref Assertions a, error err, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Errorf⁔(ref a, err, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Eventually(this ref Assertions a, Func<bool> condition, time.Duration waitFor, time.Duration tick, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Eventually⁔(ref a, condition, waitFor, tick, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void EventuallyWithT(this ref Assertions a, Action<ж<Δassert.CollectT>> condition, time.Duration waitFor, time.Duration tick, params ꓸꓸꓸany msgAndArgsʗp) => require_package.EventuallyWithT⁔(ref a, condition, waitFor, tick, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void EventuallyWithTf(this ref Assertions a, Action<ж<Δassert.CollectT>> condition, time.Duration waitFor, time.Duration tick, @string msg, params ꓸꓸꓸany argsʗp) => require_package.EventuallyWithTf⁔(ref a, condition, waitFor, tick, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Eventuallyf(this ref Assertions a, Func<bool> condition, time.Duration waitFor, time.Duration tick, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Eventuallyf⁔(ref a, condition, waitFor, tick, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Exactly(this ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Exactly⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Exactlyf(this ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Exactlyf⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Fail(this ref Assertions a, @string failureMessage, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Fail⁔(ref a, failureMessage, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void FailNow(this ref Assertions a, @string failureMessage, params ꓸꓸꓸany msgAndArgsʗp) => require_package.FailNow⁔(ref a, failureMessage, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void FailNowf(this ref Assertions a, @string failureMessage, @string msg, params ꓸꓸꓸany argsʗp) => require_package.FailNowf⁔(ref a, failureMessage, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Failf(this ref Assertions a, @string failureMessage, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Failf⁔(ref a, failureMessage, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void False(this ref Assertions a, bool value, params ꓸꓸꓸany msgAndArgsʗp) => require_package.False⁔(ref a, value, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Falsef(this ref Assertions a, bool value, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Falsef⁔(ref a, value, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void FileExists(this ref Assertions a, @string path, params ꓸꓸꓸany msgAndArgsʗp) => require_package.FileExists⁔(ref a, path, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void FileExistsf(this ref Assertions a, @string path, @string msg, params ꓸꓸꓸany argsʗp) => require_package.FileExistsf⁔(ref a, path, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Greater(this ref Assertions a, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Greater⁔(ref a, e1, e2, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void GreaterOrEqual(this ref Assertions a, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) => require_package.GreaterOrEqual⁔(ref a, e1, e2, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void GreaterOrEqualf(this ref Assertions a, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) => require_package.GreaterOrEqualf⁔(ref a, e1, e2, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Greaterf(this ref Assertions a, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Greaterf⁔(ref a, e1, e2, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void HTTPBodyContains(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, params ꓸꓸꓸany msgAndArgsʗp) => require_package.HTTPBodyContains⁔(ref a, handler, method, urlΔ1, values, str, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void HTTPBodyContainsf(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, @string msg, params ꓸꓸꓸany argsʗp) => require_package.HTTPBodyContainsf⁔(ref a, handler, method, urlΔ1, values, str, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void HTTPBodyNotContains(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, params ꓸꓸꓸany msgAndArgsʗp) => require_package.HTTPBodyNotContains⁔(ref a, handler, method, urlΔ1, values, str, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void HTTPBodyNotContainsf(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, @string msg, params ꓸꓸꓸany argsʗp) => require_package.HTTPBodyNotContainsf⁔(ref a, handler, method, urlΔ1, values, str, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void HTTPError(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, params ꓸꓸꓸany msgAndArgsʗp) => require_package.HTTPError⁔(ref a, handler, method, urlΔ1, values, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void HTTPErrorf(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, @string msg, params ꓸꓸꓸany argsʗp) => require_package.HTTPErrorf⁔(ref a, handler, method, urlΔ1, values, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void HTTPRedirect(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, params ꓸꓸꓸany msgAndArgsʗp) => require_package.HTTPRedirect⁔(ref a, handler, method, urlΔ1, values, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void HTTPRedirectf(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, @string msg, params ꓸꓸꓸany argsʗp) => require_package.HTTPRedirectf⁔(ref a, handler, method, urlΔ1, values, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void HTTPStatusCode(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, nint statuscode, params ꓸꓸꓸany msgAndArgsʗp) => require_package.HTTPStatusCode⁔(ref a, handler, method, urlΔ1, values, statuscode, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void HTTPStatusCodef(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, nint statuscode, @string msg, params ꓸꓸꓸany argsʗp) => require_package.HTTPStatusCodef⁔(ref a, handler, method, urlΔ1, values, statuscode, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void HTTPSuccess(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, params ꓸꓸꓸany msgAndArgsʗp) => require_package.HTTPSuccess⁔(ref a, handler, method, urlΔ1, values, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void HTTPSuccessf(this ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, @string msg, params ꓸꓸꓸany argsʗp) => require_package.HTTPSuccessf⁔(ref a, handler, method, urlΔ1, values, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Implements(this ref Assertions a, any interfaceObject, any @object, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Implements⁔(ref a, interfaceObject, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Implementsf(this ref Assertions a, any interfaceObject, any @object, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Implementsf⁔(ref a, interfaceObject, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void InDelta(this ref Assertions a, any expected, any actual, float64 delta, params ꓸꓸꓸany msgAndArgsʗp) => require_package.InDelta⁔(ref a, expected, actual, delta, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void InDeltaMapValues(this ref Assertions a, any expected, any actual, float64 delta, params ꓸꓸꓸany msgAndArgsʗp) => require_package.InDeltaMapValues⁔(ref a, expected, actual, delta, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void InDeltaMapValuesf(this ref Assertions a, any expected, any actual, float64 delta, @string msg, params ꓸꓸꓸany argsʗp) => require_package.InDeltaMapValuesf⁔(ref a, expected, actual, delta, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void InDeltaSlice(this ref Assertions a, any expected, any actual, float64 delta, params ꓸꓸꓸany msgAndArgsʗp) => require_package.InDeltaSlice⁔(ref a, expected, actual, delta, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void InDeltaSlicef(this ref Assertions a, any expected, any actual, float64 delta, @string msg, params ꓸꓸꓸany argsʗp) => require_package.InDeltaSlicef⁔(ref a, expected, actual, delta, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void InDeltaf(this ref Assertions a, any expected, any actual, float64 delta, @string msg, params ꓸꓸꓸany argsʗp) => require_package.InDeltaf⁔(ref a, expected, actual, delta, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void InEpsilon(this ref Assertions a, any expected, any actual, float64 epsilon, params ꓸꓸꓸany msgAndArgsʗp) => require_package.InEpsilon⁔(ref a, expected, actual, epsilon, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void InEpsilonSlice(this ref Assertions a, any expected, any actual, float64 epsilon, params ꓸꓸꓸany msgAndArgsʗp) => require_package.InEpsilonSlice⁔(ref a, expected, actual, epsilon, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void InEpsilonSlicef(this ref Assertions a, any expected, any actual, float64 epsilon, @string msg, params ꓸꓸꓸany argsʗp) => require_package.InEpsilonSlicef⁔(ref a, expected, actual, epsilon, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void InEpsilonf(this ref Assertions a, any expected, any actual, float64 epsilon, @string msg, params ꓸꓸꓸany argsʗp) => require_package.InEpsilonf⁔(ref a, expected, actual, epsilon, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void IsDecreasing(this ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) => require_package.IsDecreasing⁔(ref a, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void IsDecreasingf(this ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) => require_package.IsDecreasingf⁔(ref a, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void IsIncreasing(this ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) => require_package.IsIncreasing⁔(ref a, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void IsIncreasingf(this ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) => require_package.IsIncreasingf⁔(ref a, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void IsNonDecreasing(this ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) => require_package.IsNonDecreasing⁔(ref a, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void IsNonDecreasingf(this ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) => require_package.IsNonDecreasingf⁔(ref a, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void IsNonIncreasing(this ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) => require_package.IsNonIncreasing⁔(ref a, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void IsNonIncreasingf(this ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) => require_package.IsNonIncreasingf⁔(ref a, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void IsNotType(this ref Assertions a, any theType, any @object, params ꓸꓸꓸany msgAndArgsʗp) => require_package.IsNotType⁔(ref a, theType, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void IsNotTypef(this ref Assertions a, any theType, any @object, @string msg, params ꓸꓸꓸany argsʗp) => require_package.IsNotTypef⁔(ref a, theType, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void IsType(this ref Assertions a, any expectedType, any @object, params ꓸꓸꓸany msgAndArgsʗp) => require_package.IsType⁔(ref a, expectedType, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void IsTypef(this ref Assertions a, any expectedType, any @object, @string msg, params ꓸꓸꓸany argsʗp) => require_package.IsTypef⁔(ref a, expectedType, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void JSONEq(this ref Assertions a, @string expected, @string actual, params ꓸꓸꓸany msgAndArgsʗp) => require_package.JSONEq⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void JSONEqf(this ref Assertions a, @string expected, @string actual, @string msg, params ꓸꓸꓸany argsʗp) => require_package.JSONEqf⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Len(this ref Assertions a, any @object, nint length, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Len⁔(ref a, @object, length, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Lenf(this ref Assertions a, any @object, nint length, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Lenf⁔(ref a, @object, length, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Less(this ref Assertions a, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Less⁔(ref a, e1, e2, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void LessOrEqual(this ref Assertions a, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) => require_package.LessOrEqual⁔(ref a, e1, e2, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void LessOrEqualf(this ref Assertions a, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) => require_package.LessOrEqualf⁔(ref a, e1, e2, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Lessf(this ref Assertions a, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Lessf⁔(ref a, e1, e2, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Negative(this ref Assertions a, any e, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Negative⁔(ref a, e, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Negativef(this ref Assertions a, any e, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Negativef⁔(ref a, e, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Never(this ref Assertions a, Func<bool> condition, time.Duration waitFor, time.Duration tick, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Never⁔(ref a, condition, waitFor, tick, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Neverf(this ref Assertions a, Func<bool> condition, time.Duration waitFor, time.Duration tick, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Neverf⁔(ref a, condition, waitFor, tick, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Nil(this ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Nil⁔(ref a, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Nilf(this ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Nilf⁔(ref a, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NoDirExists(this ref Assertions a, @string path, params ꓸꓸꓸany msgAndArgsʗp) => require_package.NoDirExists⁔(ref a, path, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NoDirExistsf(this ref Assertions a, @string path, @string msg, params ꓸꓸꓸany argsʗp) => require_package.NoDirExistsf⁔(ref a, path, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NoError(this ref Assertions a, error err, params ꓸꓸꓸany msgAndArgsʗp) => require_package.NoError⁔(ref a, err, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NoErrorf(this ref Assertions a, error err, @string msg, params ꓸꓸꓸany argsʗp) => require_package.NoErrorf⁔(ref a, err, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NoFileExists(this ref Assertions a, @string path, params ꓸꓸꓸany msgAndArgsʗp) => require_package.NoFileExists⁔(ref a, path, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NoFileExistsf(this ref Assertions a, @string path, @string msg, params ꓸꓸꓸany argsʗp) => require_package.NoFileExistsf⁔(ref a, path, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotContains(this ref Assertions a, any s, any contains, params ꓸꓸꓸany msgAndArgsʗp) => require_package.NotContains⁔(ref a, s, contains, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotContainsf(this ref Assertions a, any s, any contains, @string msg, params ꓸꓸꓸany argsʗp) => require_package.NotContainsf⁔(ref a, s, contains, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotElementsMatch(this ref Assertions a, any listA, any listB, params ꓸꓸꓸany msgAndArgsʗp) => require_package.NotElementsMatch⁔(ref a, listA, listB, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotElementsMatchf(this ref Assertions a, any listA, any listB, @string msg, params ꓸꓸꓸany argsʗp) => require_package.NotElementsMatchf⁔(ref a, listA, listB, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotEmpty(this ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) => require_package.NotEmpty⁔(ref a, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotEmptyf(this ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) => require_package.NotEmptyf⁔(ref a, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotEqual(this ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) => require_package.NotEqual⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotEqualValues(this ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) => require_package.NotEqualValues⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotEqualValuesf(this ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) => require_package.NotEqualValuesf⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotEqualf(this ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) => require_package.NotEqualf⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotErrorAs(this ref Assertions a, error err, any target, params ꓸꓸꓸany msgAndArgsʗp) => require_package.NotErrorAs⁔(ref a, err, target, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotErrorAsf(this ref Assertions a, error err, any target, @string msg, params ꓸꓸꓸany argsʗp) => require_package.NotErrorAsf⁔(ref a, err, target, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotErrorIs(this ref Assertions a, error err, error target, params ꓸꓸꓸany msgAndArgsʗp) => require_package.NotErrorIs⁔(ref a, err, target, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotErrorIsf(this ref Assertions a, error err, error target, @string msg, params ꓸꓸꓸany argsʗp) => require_package.NotErrorIsf⁔(ref a, err, target, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotImplements(this ref Assertions a, any interfaceObject, any @object, params ꓸꓸꓸany msgAndArgsʗp) => require_package.NotImplements⁔(ref a, interfaceObject, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotImplementsf(this ref Assertions a, any interfaceObject, any @object, @string msg, params ꓸꓸꓸany argsʗp) => require_package.NotImplementsf⁔(ref a, interfaceObject, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotNil(this ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) => require_package.NotNil⁔(ref a, @object, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotNilf(this ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) => require_package.NotNilf⁔(ref a, @object, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotPanics(this ref Assertions a, Δassert.PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) => require_package.NotPanics⁔(ref a, f, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotPanicsf(this ref Assertions a, Δassert.PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) => require_package.NotPanicsf⁔(ref a, f, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotRegexp(this ref Assertions a, any rx, any str, params ꓸꓸꓸany msgAndArgsʗp) => require_package.NotRegexp⁔(ref a, rx, str, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotRegexpf(this ref Assertions a, any rx, any str, @string msg, params ꓸꓸꓸany argsʗp) => require_package.NotRegexpf⁔(ref a, rx, str, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotSame(this ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) => require_package.NotSame⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotSamef(this ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) => require_package.NotSamef⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotSubset(this ref Assertions a, any list, any subset, params ꓸꓸꓸany msgAndArgsʗp) => require_package.NotSubset⁔(ref a, list, subset, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotSubsetf(this ref Assertions a, any list, any subset, @string msg, params ꓸꓸꓸany argsʗp) => require_package.NotSubsetf⁔(ref a, list, subset, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotZero(this ref Assertions a, any i, params ꓸꓸꓸany msgAndArgsʗp) => require_package.NotZero⁔(ref a, i, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotZerof(this ref Assertions a, any i, @string msg, params ꓸꓸꓸany argsʗp) => require_package.NotZerof⁔(ref a, i, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Panics(this ref Assertions a, Δassert.PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Panics⁔(ref a, f, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void PanicsWithError(this ref Assertions a, @string errString, Δassert.PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) => require_package.PanicsWithError⁔(ref a, errString, f, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void PanicsWithErrorf(this ref Assertions a, @string errString, Δassert.PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) => require_package.PanicsWithErrorf⁔(ref a, errString, f, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void PanicsWithValue(this ref Assertions a, any expected, Δassert.PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) => require_package.PanicsWithValue⁔(ref a, expected, f, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void PanicsWithValuef(this ref Assertions a, any expected, Δassert.PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) => require_package.PanicsWithValuef⁔(ref a, expected, f, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Panicsf(this ref Assertions a, Δassert.PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Panicsf⁔(ref a, f, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Positive(this ref Assertions a, any e, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Positive⁔(ref a, e, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Positivef(this ref Assertions a, any e, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Positivef⁔(ref a, e, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Regexp(this ref Assertions a, any rx, any str, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Regexp⁔(ref a, rx, str, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Regexpf(this ref Assertions a, any rx, any str, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Regexpf⁔(ref a, rx, str, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Same(this ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Same⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Samef(this ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Samef⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Subset(this ref Assertions a, any list, any subset, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Subset⁔(ref a, list, subset, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Subsetf(this ref Assertions a, any list, any subset, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Subsetf⁔(ref a, list, subset, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void True(this ref Assertions a, bool value, params ꓸꓸꓸany msgAndArgsʗp) => require_package.True⁔(ref a, value, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Truef(this ref Assertions a, bool value, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Truef⁔(ref a, value, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void WithinDuration(this ref Assertions a, time.Time expected, time.Time actual, time.Duration delta, params ꓸꓸꓸany msgAndArgsʗp) => require_package.WithinDuration⁔(ref a, expected, actual, delta, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void WithinDurationf(this ref Assertions a, time.Time expected, time.Time actual, time.Duration delta, @string msg, params ꓸꓸꓸany argsʗp) => require_package.WithinDurationf⁔(ref a, expected, actual, delta, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void WithinRange(this ref Assertions a, time.Time actual, time.Time start, time.Time end, params ꓸꓸꓸany msgAndArgsʗp) => require_package.WithinRange⁔(ref a, actual, start, end, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void WithinRangef(this ref Assertions a, time.Time actual, time.Time start, time.Time end, @string msg, params ꓸꓸꓸany argsʗp) => require_package.WithinRangef⁔(ref a, actual, start, end, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void YAMLEq(this ref Assertions a, @string expected, @string actual, params ꓸꓸꓸany msgAndArgsʗp) => require_package.YAMLEq⁔(ref a, expected, actual, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void YAMLEqf(this ref Assertions a, @string expected, @string actual, @string msg, params ꓸꓸꓸany argsʗp) => require_package.YAMLEqf⁔(ref a, expected, actual, msg, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Zero(this ref Assertions a, any i, params ꓸꓸꓸany msgAndArgsʗp) => require_package.Zero⁔(ref a, i, msgAndArgsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Zerof(this ref Assertions a, any i, @string msg, params ꓸꓸꓸany argsʗp) => require_package.Zerof⁔(ref a, i, msg, argsʗp);
}
// </MethodForwarders>
