// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
using ast = go.go.ast_package;
// </ImportedTypeAliases>

using go;
using static go.go.printer_package;
using static go.go.printer_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<limitWriter, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<visitor, go.go.ast_package.Visitor>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(limitWriter))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("go/printer/performance_test.go", "performance_test.cs", "ABo6goL6kpSCgqaCgqaCgoKmgpS4goKyzKKClIKCgriigpSCgoI=")]
[assembly: GoPositionMap("go/printer/printer_test.go", "printer_test.cs", "AB44lAAJHsSCgriCgriCgpSCqJKCuIKCpqiSgoKUqJKClKaCgoKCpoKCgriCgpS4goKCuIKCpriCgoKUgsqUgpKCuMYADhgAGDKCgoKCgoKCggAQFLKcgoKCpoKClIKCgriCgoK6koKCgriCAA4KkoKCgoKUgoKCvNKCgoKmgIKkgILYABsOsoIAASKCgqaCgoKmgoKCyoKClKiSgpKClKiSgoKUABgMsgACHIKCqJKCgsqCgu6CgoKUgriCgpSCuJKSgriCACcMogABFgACHIKCqJKCgpSmgrjcgoKCgqaCgoKmgoLK3IKCgoKmgoKCpoKCAAgKgoiygoKmgoKmoqKCgpSCgoKUgoKUgqaCABASogAIFIKClJSagv6yAAkUgoKUkgAIErKCgoKClIIACgiSgoKCgpSCgpSigoKCpoIADg6iiIKCACYIggAFKoKCgqaUgoKmgqaUgoKmggALCIKCgoKCpoKCgoKCuIKC/KSSgoKCqJKCgpSmgpSCgoKUlIIAEQyijoKCgriCgpSCgpSCggAJCO6CgoKCgqa4goKUgr7CsoKCgoKC", "151-154:1;203-208:1;347-350:1;551-573:1")]
// </GoSourcePositionMaps>

namespace go.go;

using static global::go.go.printer_package;
using static global::go.go.printer_internal_test_package;
using ast = global::go.go.ast_package;

[GoPackage("printer")]
public static partial class printer_internal_test_package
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
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸflag() => builtin.initPackage(typeof(flag_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸast() => builtin.initPackage(typeof(global::go.go.ast_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸparser() => builtin.initPackage(typeof(global::go.go.parser_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸprinter() => builtin.initPackage(typeof(global::go.go.printer_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸtoken() => builtin.initPackage(typeof(global::go.go.token_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸdiff() => builtin.initPackage(typeof(global::go.@internal.diff_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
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
[GoMethodHost(typeof(printer_internal_test_package.limitWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class printer_internal_testᴛlimitWriter;
[GoMethodHost(typeof(printer_internal_test_package.visitor)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class printer_internal_testᴛvisitor;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class printer_internal_testᴛlimitWriter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Write(this ref limitWriter l, slice<byte> buf) => printer_internal_test_package.Write⁔(ref l, buf);
}
partial class printer_internal_testᴛvisitor {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ast.Visitor /*w*/ Visit(this visitor v, ast.Node n) => printer_internal_test_package.Visit⁔(v, n);
}
// </MethodForwarders>
