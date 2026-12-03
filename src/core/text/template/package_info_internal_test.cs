// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static go.text.template_package;
using static go.text.template_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b6120696e743b206220737472696e677d", "Δtype")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<CustomError, error>(Pointer = true)]
[assembly: GoImplement<ErrorWriter, io_package.Writer>]
[assembly: GoImplement<S, I>]
[assembly: GoImplement<T, I>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("exec_test.cs", 868, 5, 0)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("text/template/exec_test.go", "exec_test.cs", "ABcqAE6eAYIADhaigpQACg6igpSmtAA4WLLGAAkOAAgOlrKmoqaipqKCgoKokqaCpoKmgqaCgoKmgoKClKaWkoKUqJLmgoKUpoIADR6C5gDMA6AHgoKCgtyCgoKCAAgQooKCgpTmgqaCpoKmoqiSgpSCkoKUlOiS6JKokqaigoKUpoKmooKUgoKUpoKmgqaigsgADRqCgoKClJSCgpSCgpSCtILGgraCgsqCpgAVEIKCgoKCgoKCgoKUgpSUlJSCgpSCgoKUggAKDJKCgoKClIKCgoKClAAYGpKCgpSCgoKUgoKCAAoM1pKGyIKUgviCAAkYgoKCACg4ggAjSIKClIKUgoKUgoKmgoKClIKCAAsIlJSCgoKCAA8KlIKCgoKUgoKCpoKClIKCgpSCgoKmgoL4goKClIKCggAJFACDAfQBgoIACiKCgoKClIKCgoKUgoKUggAQCoKmgoKUlIKClIKCgqaCgoKClIKCgqaCgoKClIKCgqaCgoKmgoKCAAkMooKClIKC7LiCAAsGlIKClIKClIKmgoKUgoKUgoKUgoK4gqaC7oK6gsqCyoIACAiCgoIAFzaCgoLKgoKClN6CABYEgryCgpSSgqaCgpSAgraCgpSAggAQCIIAKFqykpKCgoKUggAODIKClJKCgoKUgoK43LiCkoKCgpSCAA0K7gAgSIKSggAHFIKCgpSUgoKUggALDJKUpgAfSoKCgoKUgoKCgoKUAAsKggAxboKCgoKUgoKCgoKUABEMlJKCgoKUgoKUgriCgoKCqJKCgoKClIIACgqSgpKCgoKCggALCpKUgoKmgoKmgpSCgqKCgoKClIKCpqYADwqijoKUlIKUgg==", "754-760:1;764-770:1;806-811:1;867-867:1;1013-1015:1;1552-1554:1;1645-1655:1;1745-1747:1;1774-1776:1;1925-1925:1;1977-1989:1", "", "149=NewBuffer/1/1/37,New/1/2/38,newInt/1/1/39,newString/1/1/40,newIntSlice/1/1/41,newUnsafePointer/1/1/42,New/2/2/52,Parse/1/1/52,Must/1/1/52;344=NewBufferString/1/1/121,fVal1/1/5/336,fVal1/2/5/337,fVal1/3/5/338,fVal2/1/6/339,fVal2/2/6/340,fVal2/3/6/341,fVal2/4/6/342,fVal2/5/6/343,fVal1/4/5/344,fVal1/5/5/345,fVal2/6/6/346,rangeTestData/1/12/347,rangeTestData/2/12/348,rangeTestData/3/12/349,rangeTestData/4/12/350,rangeTestData/5/12/351,rangeTestData/6/12/352,rangeTestData/7/12/353,rangeTestData/8/12/354,rangeTestData/9/12/355,rangeTestData/10/12/356,rangeTestData/11/12/357,rangeTestData/12/12/359;1139=Parse/1/1/2", "", "1747:51,1748:9")]
[assembly: GoPositionMap("text/template/multi_test.go", "multi_test.cs", "AB08ABImgoKClIK0gsaClKSClIKClIKCgoKUgoLsACA2lIKClIKClAALBoKCgpSCgoKU9oKCgpSCgpSCgoKUAAwGgpSCgoK4goKCgpSmgoKCgpTMAAkIgoKClOaCgoKUABIWlIKClIKClIKCpIKClIKCpoKClIKokoKClIKmgoKClIKUgoKCgoKAkgAICJSCgpSCgqaCgpSCgpaSgoKUggAJCpKCgoKClIIADAaCgoKClIKUgvqSggAJCJKCgpSCgpSCggALCJSClIKUgpSCpoKCgpSCpoIACQimgoCCpICCpICCAAoIggAIGoKUmIKCgqaCgoKUggALELr4goKCgpSCgoKmgoKCzJKCgpSC")]
// </GoSourcePositionMaps>

namespace go.text;

using static go.text.template_package;
using static go.text.template_internal_test_package;

[GoPackage("template")]
public static partial class template_internal_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoValueClone("AI")] partial struct T {}
    [GoLocalName("A")] partial struct TestIssue48215_A {}
    [GoLocalName("B")] partial struct TestIssue48215_B {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸflag() => builtin.initPackage(typeof(flag_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸiter() => builtin.initPackage(typeof(iter_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸosꓸexec() => builtin.initPackage(typeof(go.os.exec_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtextꓸtemplate() => builtin.initPackage(typeof(go.text.template_package));
    [GoInit] internal static void initᴛᴛimportꓸtextꓸtemplateꓸparse() => builtin.initPackage(typeof(go.text.template.parse_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(template_internal_test_package.CustomError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class template_internal_testᴛCustomError;
[GoMethodHost(typeof(template_internal_test_package.ErrorWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class template_internal_testᴛErrorWriter;
[GoMethodHost(typeof(template_internal_test_package.S)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class template_internal_testᴛS;
[GoMethodHost(typeof(template_internal_test_package.T)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class template_internal_testᴛT;
[GoMethodHost(typeof(template_internal_test_package.U)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class template_internal_testᴛU;
[GoMethodHost(typeof(template_internal_test_package.V)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class template_internal_testᴛV;
[GoMethodHost(typeof(template_internal_test_package.W)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class template_internal_testᴛW;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class template_internal_testᴛCustomError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this ref CustomError _) => template_internal_test_package.Error⁔(ref _);
}
partial class template_internal_testᴛErrorWriter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint, error) Write(this ErrorWriter e, slice<byte> p) => template_internal_test_package.Write⁔(e, p);
}
partial class template_internal_testᴛS {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Method0(this S _) => template_internal_test_package.Method0⁔(_);
}
partial class template_internal_testᴛT {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Method0(this ref T t) => template_internal_test_package.Method0⁔(ref t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Method1(this ref T t, nint a) => template_internal_test_package.Method1⁔(ref t, a);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Method2(this ref T t, uint16 a, @string b) => template_internal_test_package.Method2⁔(ref t, a, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Method3(this ref T t, any v) => template_internal_test_package.Method3⁔(ref t, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<T> Copy(this ref T t) => template_internal_test_package.Copy⁔(ref t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<nint> MAdd(this ref T t, nint a, slice<nint> b) => template_internal_test_package.MAdd⁔(ref t, a, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (bool, error) MyError(this ref T t, bool error) => template_internal_test_package.MyError⁔(ref t, error);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<U> GetU(this ref T t) => template_internal_test_package.GetU⁔(ref t);
}
partial class template_internal_testᴛU {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string TrueFalse(this ref U u, bool b) => template_internal_test_package.TrueFalse⁔(ref u, b);
}
partial class template_internal_testᴛV {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ж<V> Ꮡv) => template_internal_test_package.String⁔(Ꮡv);
}
partial class template_internal_testᴛW {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this ж<W> Ꮡw) => template_internal_test_package.Error⁔(Ꮡw);
}
// </MethodForwarders>
