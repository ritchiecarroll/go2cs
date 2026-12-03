// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static go.encoding.base32_package;
using static go.encoding.base32_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<badReader, io_package.Reader>(Pointer = true)]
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
[assembly: GoPositionMap("encoding/base32/base32_test.go", "base32_test.cs", "ABUqABQqyqKCgoKUAAgGgoKCgoK4goKCgoKCAA0IgoKCgoKCgoKUgoKUgoIACAiCgoKSlIKClIKUyoKCgoKClIKClIKUABgKgoKCgoKCgpSUgoKUgoKUgoKCggANCoKCkoKCgpSCgoKUAAok8oKClIKUgpSCgoKUggAPCqKCADJwsoKCgoKUlIKCgoKCgoK4ggAJDKKCgoKCgoKCggAKDqKCgoKCgoKCgoKCgoL4goKSgoKCgoKClIKUAA4IggAYOIKCgoKClJSUxAAJCoKCgoKClIKCgoKUgoKUgoKmgoKCgqa4goKCgoKUggAKCpQAChamuNaCAAwWlJKCgqaSgoKCpoK4ooKCgoK4ooKCgriigoKCgoKmooKCgriCgoKClIKUgsqCgoKClIKUgsqC/IKEgpSCgqaCAAgMgpSCgqaCggAJCIIANHKCgqaigpSmgpSCAAoMggAaPLKCooKUpoKUgoKCAAoKooIAFTaUgrSCpIKCAAoKooIAECyUgrSCpIKCyoLagoSCgoKUgoKmlILcgtqCgoKCpoKCpoLcgtqCgoKCgqaUlIKCgoKClIK4gg==", "663-668:1;713-718:1", "", "682=WithPadding/1/2/2,WithPadding/2/2/3;962=WithPadding/1/1/2;990=WithPadding/1/1/2;1016=WithPadding/1/1/2")]
// </GoSourcePositionMaps>

namespace go.encoding;

using static go.encoding.base32_package;
using static go.encoding.base32_internal_test_package;

[GoPackage("base32")]
public static partial class base32_internal_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoLocalName("test")] partial struct TestDecodedLen_test {}
    [GoLocalName("test")] partial struct TestEncodedLen_test {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(base32_internal_test_package.badReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class base32_internal_testᴛbadReader;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class base32_internal_testᴛbadReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this ref badReader b, slice<byte> p) => base32_internal_test_package.Read⁔(ref b, p);
}
// </MethodForwarders>
