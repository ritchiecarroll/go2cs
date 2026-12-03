// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
using net = go.net_package;
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static go.net.smtp_package;
using static go.net.smtp_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<TestClientAuthTrimSpace_fake, io_package.ReadWriter>]
[assembly: GoImplement<TestClientAuthTrimSpace_fake, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<TestClientAuthTrimSpace_fake, io_package.Writer>(Promoted = true)]
[assembly: GoImplement<faker, io_package.ReadWriteCloser>]
[assembly: GoImplement<faker, io_package.ReadWriter>(Promoted = true)]
[assembly: GoImplement<faker, net_package.Conn>]
[assembly: GoImplement<toServerEmptyAuth, global::go.net.smtp_package.Auth>]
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
[assembly: GoPositionMap("net/smtp/smtp_test.go", "smtp_test.cs", "ACA83IKCgoKClIKUgpSCgoKCgoKUgoIAFQyEABtAgoKCgoKUggAPDJKEgoK+goKUgoKCgpIADhSCpoLugoKCgoIAJQSCgpSCgoKClIKUgpSCpoKAgqSAgraCpoKUgpSCuIKCgqaClIKUgpSClI6CgpSClIKmgqaCgoIAQFSCiJqCgoKCgoKUgIKkgIKkgoKCAHMIgrKUgoKCgpSmkgADGJSAgqSCgIKkgIK2goKCgriSAAMalICCpICCpICCpICCpICCtoKCgoK4kgADHJSAgqSAgqSAgqSAgqSAgraCgoKCuJIAAxyUgIKkgIKkgIKkgIKkgIK2goKCgriSAAMelICCpIKAgqSAgqSAgqSAgraCgoKCyoKClIKCkoKUgoKCgpSSgIKkgIKkgqaCgpQAERyCgpSCgoKCgoKUkoKUgqaCgoKUABMggoKCppSCgoKCuJKCgoKUpIKCgpSUgoKClKSCgpSClAALBISCpoKCgoKCgoKCgpSSgpSUgoKUtIKCxrSCgrS0goLGtLSCgoKC2LS2gqaCgoKmAAkQABIiABcagoKCgoKCgpSmkrSUgoKClKSCgoKCgpSClIKCgoKCgoKUgriUjIKmnoKmgoKCgpQAKDSCgoKUpIKigoKCkpSkgoKCgpKUgoKSlIKCkpSUjIKUgpSCgpTUgoKCgoKCgoKClKSCgpSCgoKmgoKClAATIIKClIKSgqLEgoKUkoKUgpSUgoKSgoKigoKCgpSSgpSCooKCgoKUkoKCgoKUkoKClIKUgoKC1IKCgpSClO6CAAwIkpKCgoKkgoK0goKClIKCgqS2AAgGgpKCgqS0tLSCAA8MgqS2poKCgpKC+IKCggAJFAAYLgAfPA==", "323-333:1;335-367:2;369-407:3;409-448:4;450-489:5;491-532:6;541-544:1;637-650:1;793-828:1;891-917:1;988-990:1;1009-1020:1;1021-1043:2;1126-1129:1;1128-1128:1.1", "1069=net/smtp.smtpSender.send;1096=net/smtp.smtpSender.send", "33=PlainAuth/1/2/1,PlainAuth/2/2/2,CRAMMD5Auth/1/1/3;142=NewReader/1/1/4", "753:17,803:17,860:21,875:17,913:21,1054:17,1062:21,1070:21,1162:17,1168:21,1176:21,1229:17,1272:17,1287:17,1299:17,1305:21,1312:21,1320:21,1327:21,1404:25")]
// </GoSourcePositionMaps>

namespace go.net;

using static go.net.smtp_package;
using static go.net.smtp_internal_test_package;
using net = go.net_package;
using time = go.time_package;

[GoPackage("smtp")]
public static partial class smtp_internal_test_package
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
    [GoInit] internal static void initᴛᴛimportꓸbufio() => builtin.initPackage(typeof(bufio_package));
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸtls() => builtin.initPackage(typeof(crypto.tls_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸx509() => builtin.initPackage(typeof(crypto.x509_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸsmtp() => builtin.initPackage(typeof(go.net.smtp_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸtextproto() => builtin.initPackage(typeof(go.net.textproto_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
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
[GoMethodHost(typeof(smtp_internal_test_package.faker)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class smtp_internal_testᴛfaker;
[GoMethodHost(typeof(smtp_internal_test_package.smtpSender)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class smtp_internal_testᴛsmtpSender;
[GoMethodHost(typeof(smtp_internal_test_package.toServerEmptyAuth)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class smtp_internal_testᴛtoServerEmptyAuth;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class smtp_internal_testᴛfaker {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this faker f) => smtp_internal_test_package.Close⁔(f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this faker f) => smtp_internal_test_package.LocalAddr⁔(f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this faker f) => smtp_internal_test_package.RemoteAddr⁔(f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this faker f, time.Time _) => smtp_internal_test_package.SetDeadline⁔(f, _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this faker f, time.Time _) => smtp_internal_test_package.SetReadDeadline⁔(f, _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this faker f, time.Time _) => smtp_internal_test_package.SetWriteDeadline⁔(f, _);
}
partial class smtp_internal_testᴛsmtpSender {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void send(this smtpSender s, @string f) => smtp_internal_test_package.send⁔(s, f);
}
partial class smtp_internal_testᴛtoServerEmptyAuth {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string proto, slice<byte> toServer, error err) Start(this toServerEmptyAuth _, ж<global::go.net.smtp_package.ServerInfo> Ꮡserver) => smtp_internal_test_package.Start⁔(_, Ꮡserver);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte> toServer, error err) Next(this toServerEmptyAuth _, slice<byte> fromServer, bool more) => smtp_internal_test_package.Next⁔(_, fromServer, more);
}
// </MethodForwarders>
