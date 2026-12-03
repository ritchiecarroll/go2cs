// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static go.text.scanner_package;
using static go.text.scanner_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<StringReader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<countReader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<errReader, io_package.Reader>]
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
[assembly: GoPositionMap("text/scanner/scanner_test.go", "scanner_test.cs", "ABYssoKCgpSUpoKCgoKCgoKUlIK4AAoWgoIAChYAmgG2AoKCgpSmooKUgpSCgqaCgsqigoKCuIKCgoKmpoKCgoKCgoKClJSmgoIACgaCgoKCgoK2goKCgpKSkoK4goKCgoKCgoKUgpSClIKCpoK4goKCgoKCgoKClJSClIK4goKCgoKCgpSUgriCgriCgoIADAaCgriGgoKCgoKCgoKCgqaCgoKCgoKCgoKCgoKCgoKCgoKCgriCgpSCgpSClIKCgoKCuIKCgoKUgpSClKaCgrSClIIAHQiCgoKUgoKUgoKUgoKUgpSCgoKCgoKCgpSCgoKCguyCpoKCgoKCgpSmgoKkgriCgsqigpSCpqKCgoKCgqYACAaUgoKCpoKClIKUgriCgpSClIK4goKCgoKCgoKCgoKCgoKClIKUgriCgoKCgoKCgoKCgoKUgpSC3IKC5oKmlIKCpoKCpoK4gqaUgoKmgoKmgviCgoKCgoKmAAgIggCBAYoCgoKCgriCgoKCgoKUgqaCyoCCAAoKggAHFoKCyqKCgoKCpIKUtAAMCoKCgpSCgoKCpoKCgg==", "296-301:1;395-397:1;458-469:1;530-537:1;704-710:1;851-855:1;920-920:1")]
// </GoSourcePositionMaps>

namespace go.text;

using static go.text.scanner_package;
using static go.text.scanner_internal_test_package;

[GoPackage("scanner")]
public static partial class scanner_internal_test_package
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
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸunicodeꓸutf8() => builtin.initPackage(typeof(go.unicode.utf8_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(scanner_internal_test_package.StringReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class scanner_internal_testᴛStringReader;
[GoMethodHost(typeof(scanner_internal_test_package.countReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class scanner_internal_testᴛcountReader;
[GoMethodHost(typeof(scanner_internal_test_package.errReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class scanner_internal_testᴛerrReader;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class scanner_internal_testᴛStringReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint n, error err) Read(this ref StringReader r, slice<byte> p) => scanner_internal_test_package.Read⁔(ref r, p);
}
partial class scanner_internal_testᴛcountReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this ref countReader r, slice<byte> _) => scanner_internal_test_package.Read⁔(ref r, _);
}
partial class scanner_internal_testᴛerrReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this errReader _, slice<byte> b) => scanner_internal_test_package.Read⁔(_, b);
}
// </MethodForwarders>
