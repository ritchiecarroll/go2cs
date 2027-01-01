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
using cmp = go.github.com.google.go_cmp.cmp_package;
using reflect = go.reflect_package;
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.google.go_cmp.cmp.cmpopts_package;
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
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoForeignPromotion(typeof(go.github.com.google.go_cmp.cmp_package.Options), "filter")]
[assembly: GoImplement<go.github.com.google.go_cmp.cmp_package.Options, go.github.com.google.go_cmp.cmp_package.Option>]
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
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/cmpopts/equate.go", "equate.cs", "ABEknIKmgoIAAiiCgpSCAAoQgpSClIKClIKugryClIKugoKUgraC7oaEmAAIEIKaggACEIKCgqaCgoIAAhSigoKktLTG2pQ=", "", "56=github.com/google/go-cmp/cmp/cmpopts.approximator.compareF64;57=github.com/google/go-cmp/cmp/cmpopts.approximator.compareF32;104=github.com/google/go-cmp/cmp/cmpopts.timeApproximator.compare;178=github.com/google/go-cmp/cmp/cmpopts.typesFilter.filter", "26=Kind/1/2/1,Kind/2/2/1,Len/1/2/2,Len/2/2/2;34=Comparer/1/2/1,FilterValues/1/2/1,Comparer/2/2/2,FilterValues/2/2/2;60=Comparer/1/2/1,FilterValues/1/2/1,Comparer/2/2/2,FilterValues/2/2/2")]
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/cmpopts/ignore.go", "ignore.cs", "ABQwooK6ooLasoKChJSUlIKClIKCgqaugoLasoKClIKClLS2tMakgoKUgoKClIKmAAIYooL6ooKCgoKUlJSCgoKUqIKCroKCgpSSgoKUgpSCgpSClAADEIKCgpSSgoKUgpSCgoKUgpQ=", "160-176:1;188-205:1", "26=github.com/google/go-cmp/cmp/cmpopts.structFilter.filter;33=github.com/google/go-cmp/cmp/cmpopts.typeFilter.filter;68=github.com/google/go-cmp/cmp/cmpopts.ifaceFilter.filter;121=github.com/google/go-cmp/cmp/cmpopts.unexportedFilter.filter", "164=Ignore/1/1/16;189=Ignore/1/1/17")]
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/cmpopts/sort.go", "sort.cs", "ABBIgoKClIIACRCCsoaYoqKUgoKCgpSigpSCgoKEgpSCgriCgoKClAADNIKCgpSCAAkQgoKYgoK4goKCgoKUooKUgoKCuIKCgoKU", "59-59:1;60-60:2;69-69:1;152-152:1", "42=github.com/google/go-cmp/cmp/cmpopts.sliceSorter.filter;42=github.com/google/go-cmp/cmp/cmpopts.sliceSorter.sort;125=github.com/google/go-cmp/cmp/cmpopts.mapSorter.filter;125=github.com/google/go-cmp/cmp/cmpopts.mapSorter.sort", "38=Kind/1/1/1,Type/3/3/1,Elem/1/1/1,AssignableTo/1/1/1,Len/1/2/2,Len/2/2/2;102=Kind/1/1/1,Type/3/3/1,Key/1/1/1,AssignableTo/1/1/1,Len/1/2/2,Len/2/2/2;106=Type/1/2/1,Key/1/1/1,Type/2/2/2,Elem/1/1/2")]
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/cmpopts/struct_filter.go", "struct_filter.cs", "AA8qioIACBAAAhCCgpSCgoKClJSmgoKCpgAHQoKClIKClIKCqoKClIKClIIACAimAAIegoKCgpSAgpS4gpSCqoKIgoKCuIKUgoKUgpSC", "", "27=github.com/google/go-cmp/cmp/cmpopts.structFilter.filter")]
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/cmpopts/xform.go", "xform.cs", "AA8agoKCpgACHIKC", "", "35=github.com/google/go-cmp/cmp/cmpopts.xformFilter.filter")]
// </GoSourcePositionMaps>

namespace go.github.com.google.go_cmp.cmp;

using static go.github.com.google.go_cmp.cmp.cmpopts_package;
using cmp = go.github.com.google.go_cmp.cmp_package;
using reflect = go.reflect_package;
using time = go.time_package;

[GoPackage("cmpopts", ImportPath = "github.com/google/go-cmp/cmp/cmpopts")]
public static partial class cmpopts_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct approximator {}
    internal partial struct fieldTree {}
    internal partial struct ifaceFilter {}
    internal partial struct mapSorter {}
    internal partial struct sliceSorter {}
    internal partial struct structFilter {}
    internal partial struct timeApproximator {}
    internal partial struct typeFilter {}
    internal partial struct typesFilter {}
    internal partial struct unexportedFilter {}
    internal partial struct xformFilter {}
    public partial struct anyError {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸgoogleꓸgo_cmpꓸcmp() => builtin.initPackage(typeof(go.github.com.google.go_cmp.cmp_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸgoogleꓸgo_cmpꓸcmpꓸinternalꓸfunction() => builtin.initPackage(typeof(go.github.com.google.go_cmp.cmp.@internal.function_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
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
[GoMethodHost(typeof(cmpopts_package.anyError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpoptsᴛanyError;
[GoMethodHost(typeof(cmpopts_package.approximator)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpoptsᴛapproximator;
[GoMethodHost(typeof(cmpopts_package.fieldTree)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpoptsᴛfieldTree;
[GoMethodHost(typeof(cmpopts_package.ifaceFilter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpoptsᴛifaceFilter;
[GoMethodHost(typeof(cmpopts_package.mapSorter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpoptsᴛmapSorter;
[GoMethodHost(typeof(cmpopts_package.sliceSorter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpoptsᴛsliceSorter;
[GoMethodHost(typeof(cmpopts_package.structFilter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpoptsᴛstructFilter;
[GoMethodHost(typeof(cmpopts_package.timeApproximator)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpoptsᴛtimeApproximator;
[GoMethodHost(typeof(cmpopts_package.typeFilter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpoptsᴛtypeFilter;
[GoMethodHost(typeof(cmpopts_package.typesFilter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpoptsᴛtypesFilter;
[GoMethodHost(typeof(cmpopts_package.unexportedFilter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpoptsᴛunexportedFilter;
[GoMethodHost(typeof(cmpopts_package.xformFilter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cmpoptsᴛxformFilter;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class cmpoptsᴛanyError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this anyError _) => cmpopts_package.Error⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Is(this anyError _, error err) => cmpopts_package.Is⁔(_, err);
}
partial class cmpoptsᴛapproximator {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool compareF64(this approximator a, float64 x, float64 y) => cmpopts_package.compareF64⁔(a, x, y);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool compareF32(this approximator a, float32 x, float32 y) => cmpopts_package.compareF32⁔(a, x, y);
}
partial class cmpoptsᴛfieldTree {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void insert(this ref fieldTree ft, slice<@string> cname) => cmpopts_package.insert⁔(ref ft, cname);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool matchPrefix(this fieldTree ft, cmp.Path p) => cmpopts_package.matchPrefix⁔(ft, p);
}
partial class cmpoptsᴛifaceFilter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool filter(this ifaceFilter tf, cmp.Path p) => cmpopts_package.filter⁔(tf, p);
}
partial class cmpoptsᴛmapSorter {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static bool filter(this mapSorter ms, any x, any y) => cmpopts_package.filter⁔(ms, x, y);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any sort(this mapSorter ms, any x) => cmpopts_package.sort⁔(ms, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void checkSort(this mapSorter ms, reflect.Value v) => cmpopts_package.checkSort⁔(ms, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool less(this mapSorter ms, reflect.Value v, nint i, nint j) => cmpopts_package.less⁔(ms, v, i, j);
}
partial class cmpoptsᴛsliceSorter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool filter(this sliceSorter ss, any x, any y) => cmpopts_package.filter⁔(ss, x, y);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any sort(this sliceSorter ss, any x) => cmpopts_package.sort⁔(ss, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void checkSort(this sliceSorter ss, reflect.Value v) => cmpopts_package.checkSort⁔(ss, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool less(this sliceSorter ss, reflect.Value v, nint i, nint j) => cmpopts_package.less⁔(ss, v, i, j);
}
partial class cmpoptsᴛstructFilter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool filter(this structFilter sf, cmp.Path p) => cmpopts_package.filter⁔(sf, p);
}
partial class cmpoptsᴛtimeApproximator {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool compare(this timeApproximator a, time.Time x, time.Time y) => cmpopts_package.compare⁔(a, x, y);
}
partial class cmpoptsᴛtypeFilter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool filter(this typeFilter tf, cmp.Path p) => cmpopts_package.filter⁔(tf, p);
}
partial class cmpoptsᴛtypesFilter {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static bool filter(this typesFilter tf, cmp.Path p) => cmpopts_package.filter⁔(tf, p);
}
partial class cmpoptsᴛunexportedFilter {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static bool filter(this unexportedFilter xf, cmp.Path p) => cmpopts_package.filter⁔(xf, p);
}
partial class cmpoptsᴛxformFilter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool filter(this xformFilter xf, cmp.Path p) => cmpopts_package.filter⁔(xf, p);
}
// </MethodForwarders>
