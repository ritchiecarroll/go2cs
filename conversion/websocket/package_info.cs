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
using context = go.context_package;
using http = go.net.http_package;
using io = go.io_package;
using net = go.net_package;
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.gorilla.websocket_package;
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
[assembly: GoImplement<CloseError, error>(Pointer = true)]
[assembly: GoImplement<HandshakeError, error>]
[assembly: GoImplement<bufio_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<bytes_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<flateReadWrapper, io_package.ReadCloser>(Pointer = true)]
[assembly: GoImplement<flateWriteWrapper, io_package.WriteCloser>(Pointer = true)]
[assembly: GoImplement<httpProxyDialer, proxy_Dialer>(Pointer = true)]
[assembly: GoImplement<joinReader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<messageReader, io_package.ReadCloser>(Pointer = true)]
[assembly: GoImplement<messageWriter, io_package.WriteCloser>(Pointer = true)]
[assembly: GoImplement<netDialerFunc, proxy_Dialer>]
[assembly: GoImplement<netError, error>(Pointer = true)]
[assembly: GoImplement<net_package.Conn, io_package.Reader>]
[assembly: GoImplement<net_package.Conn, io_package.Writer>]
[assembly: GoImplement<prepareConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<proxy_PerHost, proxy_Dialer>(Pointer = true)]
[assembly: GoImplement<proxy_direct, proxy_Dialer>]
[assembly: GoImplement<proxy_socks5, proxy_Dialer>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<truncWriter, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<writeHook, io_package.Writer>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(CloseError))]
[assembly: GoFieldAccess(typeof(Conn))]
[assembly: GoFieldAccess(typeof(PreparedMessage))]
[assembly: GoFieldAccess(typeof(bufio_package.ReadWriter))]
[assembly: GoFieldAccess(typeof(go.crypto.tls_package.Config))]
[assembly: GoFieldAccess(typeof(go.net.http.httptrace_package.ClientTrace))]
[assembly: GoFieldAccess(typeof(go.net.http_package.Request))]
[assembly: GoFieldAccess(typeof(go.net.http_package.Response))]
[assembly: GoFieldAccess(typeof(go.net.url_package.URL))]
[assembly: GoFieldAccess(typeof(preparedFrame))]
[assembly: GoFieldAccess(typeof(proxy_Auth))]
[assembly: GoFieldAccess(typeof(proxy_envOnce))]
[assembly: GoFieldAccess(typeof(proxy_socks5))]
[assembly: GoFieldAccess(typeof(time_package.Timer))]
[assembly: GoFieldAccess(typeof(truncWriter))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/gorilla/websocket@v1.5.3/client.go", "client.cs", "ABsylAABGqLOABCIAYKmlLKCgoKUpLS0xqjMAAIaooKmgoKmgoKmpLS0poSmAAgSloKCAAMQgoKCgoKkgpSCAAQQpLTYgqaCgpK4lKSChoLGgoaChoLGpoKCvICSgqKCgpSCgoKUyoKCgpSCgoKUyIKCgqaSgpSCyoKCuIaCgpSClIKUgoKmgriUgqaCgriCgoKCggAFEKaCgriOgoKCpoKClIKCgpSCgqaClIKCpoKClA==", "44-46:1;254-256:1;262-264:2;266-268:3;278-280:4;286-297:5;331-335:6", "", "337=tokenListContainsValue/1/2/1,tokenListContainsValue/2/2/2,Get/1/1/3,computeAcceptKey/1/1/3", "", "278:57,279:9")]
[assembly: GoPositionMap("github.com/gorilla/websocket@v1.5.3/compression.go", "compression.cs", "ABUuuoKcgoKmgqaCgoKCgpSUAAgWgpaCgoKCgriCgqaCpoKCggAIEoKClKaCgpSCgoKClIKClO6CgpSCiJSmgoKUgoKC")]
[assembly: GoPositionMap("github.com/gorilla/websocket@v1.5.3/conn.go", "conn.cs", "ADyuAZgABxKCggAGFoKCgpS0tLS0tLS0tLS0tLSCgpSqooKCgriqooKCgqaUqJKCgoKWgoKmgoKUpoKmgqYAECaCAC16pIKCgoSUpoKUlIKmgoIACxiCgoKqgoKmgqiCqoKogqiCqqKCgoKUgqaCgoKUgqaigoCkgoKCgqaCgpSUgpSClKaigoKqooKUgqaCgoKmgpSClIKCgqaCgoKCuIK0tJSApIKCgoKmgoKClIKUqLiCgqaCpoKCgoKmgoKUgoKClKYAAhaigoKUgoKCgpQAChaCgpSCgoKCgpSqgoKWhKaCgpSClJSCgqiChKaUgoK0goKCtIKCtoKCgoKCAAMQgpSUlIKUlIKmgoKogoKmgoKCgpSUgpSmgoKmhIKClKaCgoKClIKClKaCgqaCgoKClIKClKaygpSCgoKCpoKCgoKCgpSmpoKClKiy2oKUgpSCgoKUgqqkhoKClIKCgqaCgpSClK6Cgqq2goIAAxCUgoKmgoKCgoKClIKCgpS4gqaCppSClILGgpS0gpS0toKmggACHpSCgqaCxoKCpoLMgoKCgpSqhIaCpoKCpqqCgoKCgpSCvJSCxoLGgoKCgoKUgoKmgpSmpoKCgpSCAAIapIKCpoKUgoKCgqaCgoKClL6CgqbqooKCpoSCgpSCgoKUgoKCgpSmgoKmgpS02IKClKaCqsKCgoKUgq6CrIKoggACIqKCgoKCpqiCAAIUooKCgoKCgpSmqIIAAhSCgpSsgqyCrIKugoKUgqqCiJSCgoI=", "381-381:1;454-454:1;1137-1141:1;1160-1168:1;1187-1187:1", "", "705=isData/1/1/2", "", "349:49,350:9,430:56,431:9")]
[assembly: GoPositionMap("github.com/gorilla/websocket@v1.5.3/join.go", "join.cs", "AAseggAIEoKCgoKClIK2goKClA==")]
[assembly: GoPositionMap("github.com/gorilla/websocket@v1.5.3/json.go", "json.cs", "AAwegq6CgoKUgoKClK6CAAIQgoKClIKElA==")]
[assembly: GoPositionMap("github.com/gorilla/websocket@v1.5.3/mask.go", "mask.cs", "AAwcpIKCgpSogoKCgpSogoKUloKCqIKCgqY=")]
[assembly: GoPositionMap("github.com/gorilla/websocket@v1.5.3/prepared.go", "prepared.cs", "ACBWgt6CgqqCpqKCgoKClJSCqIKCggAHEIKUgqQAHxCC", "72-92:1")]
[assembly: GoPositionMap("github.com/gorilla/websocket@v1.5.3/proxy.go", "proxy.cs", "ABUmgqaCAAcUgoKCgqaCgoKCgrjugoKqgoKCgqaCgoKU", "24-26:1")]
[assembly: GoPositionMap("github.com/gorilla/websocket@v1.5.3/server.go", "server.cs", "ABYsAAtugoKClIKUqKKCgpSCgpSmgoKCgoKCuIKUAAIWopSCpoKmgqaCpoKmgoKUgqaCgqaWgoKCgpSCuIKClIKCgqaCgqaChKaUgoSmgpSCgqiCgpSUgoKCgoKClIKUgoKUgoKCgoKElJSmlpSClIKClIKmAAJCgoKWiKqigoKUgoKUqqKqqIKClAAGEoKCqKaCgoKUlA==", "299-301:1;302-305:2", "", "239=tokenListContainsValue/2/2/1")]
[assembly: GoPositionMap("github.com/gorilla/websocket@v1.5.3/tls_handshake.go", "tls_handshake.cs", "AAgWgoCCpIKCpg==")]
[assembly: GoPositionMap("github.com/gorilla/websocket@v1.5.3/util.go", "util.cs", "ABUilIKCgoK2goKClKgAT6QBgoKCgqaqgoKCgqaqgoKUgoKUpIKCgoKClIKCtLSkgsa2qoKCgoKCgoKUgpSClIKmqoKCooKCgoKUgoKUgpSClMaoAAIagoKigoKCgpSCgoKClIKCgpSCgoKClIKUlIKUgoKUxriOgpSC")]
[assembly: GoPositionMap("github.com/gorilla/websocket@v1.5.3/x_net_proxy.go", "x_net_proxy.cs", "ABEwlIIACiKCAAUQooKCpqaCgoKCpoKCpqaCgpSGpoKCpgACEIKCooKClISClJSCgpSCgpS+gqyCqoKClIKUqIKClAAKIIKCgqaCgpSCgqaCgqaCggAEFIKClKqigoKCgoK4pKqCgriopgAJHqKCpoKCgoLOosqCgqYAEzAACxqCxqaCgpSCgpSsgoKCpoKClIKolIKClKaCtoKkgqSCqIKCgoKCgpSCtoK2griClIKCgpSUlIKUgoKUlIK2graCgqaCpoKUtLSCgqS0poKUlIK4grY=")]
// </GoSourcePositionMaps>

namespace go.github.com.gorilla;

using static go.github.com.gorilla.websocket_package;
using context = go.context_package;
using http = go.net.http_package;
using io = go.io_package;
using net = go.net_package;
using time = go.time_package;

[GoPackage("websocket", ImportPath = "github.com/gorilla/websocket")]
public static partial class websocket_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface proxy_Dialer {}
    internal partial struct flateReadWrapper {}
    internal partial struct flateWriteWrapper {}
    internal partial struct httpProxyDialer {}
    internal partial struct joinReader {}
    internal partial struct messageReader {}
    internal partial struct messageWriter {}
    internal partial struct netError {}
    internal partial struct prepareConn {}
    internal partial struct prepareKey {}
    [GoBoxViews] internal partial struct preparedFrame {}
    internal partial struct proxy_Auth {}
    internal partial struct proxy_PerHost {}
    internal partial struct proxy_direct {}
    [GoBoxViews] internal partial struct proxy_envOnce {}
    internal partial struct proxy_socks5 {}
    [GoValueClone("p")] internal partial struct truncWriter {}
    internal partial struct writeHook {}
    internal partial struct writePoolData {}
    public partial interface BufferPool {}
    public partial struct CloseError {}
    [GoValueClone("readMaskKey")] public partial struct Conn {}
    public partial struct Dialer {}
    public partial struct HandshakeError {}
    public partial struct PreparedMessage {}
    public partial struct Upgrader {}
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
    [GoInit] internal static void initᴛᴛimportꓸcompressꓸflate() => builtin.initPackage(typeof(compress.flate_package));
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸrand() => builtin.initPackage(typeof(crypto.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸsha1() => builtin.initPackage(typeof(crypto.sha1_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸtls() => builtin.initPackage(typeof(crypto.tls_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbase64() => builtin.initPackage(typeof(encoding.base64_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbinary() => builtin.initPackage(typeof(encoding.binary_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸioutil() => builtin.initPackage(typeof(go.io.ioutil_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttp() => builtin.initPackage(typeof(go.net.http_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttpꓸhttptrace() => builtin.initPackage(typeof(go.net.http.httptrace_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸurl() => builtin.initPackage(typeof(go.net.url_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸunicodeꓸutf8() => builtin.initPackage(typeof(unicode.utf8_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(websocket_package.CloseError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛCloseError;
[GoMethodHost(typeof(websocket_package.Conn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛConn;
[GoMethodHost(typeof(websocket_package.Dialer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛDialer;
[GoMethodHost(typeof(websocket_package.HandshakeError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛHandshakeError;
[GoMethodHost(typeof(websocket_package.PreparedMessage)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛPreparedMessage;
[GoMethodHost(typeof(websocket_package.Upgrader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛUpgrader;
[GoMethodHost(typeof(websocket_package.flateReadWrapper)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛflateReadWrapper;
[GoMethodHost(typeof(websocket_package.flateWriteWrapper)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛflateWriteWrapper;
[GoMethodHost(typeof(websocket_package.httpProxyDialer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛhttpProxyDialer;
[GoMethodHost(typeof(websocket_package.joinReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛjoinReader;
[GoMethodHost(typeof(websocket_package.messageReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛmessageReader;
[GoMethodHost(typeof(websocket_package.messageWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛmessageWriter;
[GoMethodHost(typeof(websocket_package.netDialerFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛnetDialerFunc;
[GoMethodHost(typeof(websocket_package.netError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛnetError;
[GoMethodHost(typeof(websocket_package.prepareConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛprepareConn;
[GoMethodHost(typeof(websocket_package.proxy_PerHost)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛproxy_PerHost;
[GoMethodHost(typeof(websocket_package.proxy_direct)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛproxy_direct;
[GoMethodHost(typeof(websocket_package.proxy_envOnce)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛproxy_envOnce;
[GoMethodHost(typeof(websocket_package.proxy_socks5)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛproxy_socks5;
[GoMethodHost(typeof(websocket_package.truncWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛtruncWriter;
[GoMethodHost(typeof(websocket_package.writeHook)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class websocketᴛwriteHook;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class websocketᴛCloseError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this ref CloseError e) => websocket_package.Error⁔(ref e);
}
partial class websocketᴛConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error setReadRemaining(this ref Conn c, int64 n) => websocket_package.setReadRemaining⁔(ref c, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Subprotocol(this ref Conn c) => websocket_package.Subprotocol⁔(ref c);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static error Close(this ref Conn c) => websocket_package.Close⁔(ref c);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static net.Addr LocalAddr(this ref Conn c) => websocket_package.LocalAddr⁔(ref c);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static net.Addr RemoteAddr(this ref Conn c) => websocket_package.RemoteAddr⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error writeFatal(this ж<Conn> Ꮡc, error err) => websocket_package.writeFatal⁔(Ꮡc, err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) read(this ref Conn c, nint n) => websocket_package.read⁔(ref c, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error write(this ж<Conn> Ꮡc, nint frameType, time.Time deadline, slice<byte> buf0, slice<byte> buf1) => websocket_package.write⁔(Ꮡc, frameType, deadline, buf0, buf1);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error writeBufs(this ref Conn c, params variadic<slice<byte>> bufsʗp) => websocket_package.writeBufs⁔(ref c, bufsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error WriteControl(this ж<Conn> Ꮡc, nint messageType, slice<byte> data, time.Time deadline) => websocket_package.WriteControl⁔(Ꮡc, messageType, data, deadline);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error beginMessage(this ж<Conn> Ꮡc, ж<messageWriter> Ꮡmw, nint messageType) => websocket_package.beginMessage⁔(Ꮡc, Ꮡmw, messageType);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (io.WriteCloser, error) NextWriter(this ж<Conn> Ꮡc, nint messageType) => websocket_package.NextWriter⁔(Ꮡc, messageType);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error WritePreparedMessage(this ж<Conn> Ꮡc, ж<PreparedMessage> Ꮡpm) => websocket_package.WritePreparedMessage⁔(Ꮡc, Ꮡpm);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static error WriteMessage(this ж<Conn> Ꮡc, nint messageType, slice<byte> data) => websocket_package.WriteMessage⁔(Ꮡc, messageType, data);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetWriteDeadline(this ref Conn c, time.Time t) => websocket_package.SetWriteDeadline⁔(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) advanceFrame(this ж<Conn> Ꮡc) => websocket_package.advanceFrame⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error handleProtocolError(this ж<Conn> Ꮡc, @string message) => websocket_package.handleProtocolError⁔(Ꮡc, message);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint messageType, io.Reader r, error err) NextReader(this ж<Conn> Ꮡc) => websocket_package.NextReader⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint messageType, slice<byte> p, error err) ReadMessage(this ж<Conn> Ꮡc) => websocket_package.ReadMessage⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static error SetReadDeadline(this ref Conn c, time.Time t) => websocket_package.SetReadDeadline⁔(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetReadLimit(this ref Conn c, int64 limit) => websocket_package.SetReadLimit⁔(ref c, limit);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Func<nint, @string, error> CloseHandler(this ref Conn c) => websocket_package.CloseHandler⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetCloseHandler(this ж<Conn> Ꮡc, Func<nint, @string, error> h) => websocket_package.SetCloseHandler⁔(Ꮡc, h);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Func<@string, error> PingHandler(this ref Conn c) => websocket_package.PingHandler⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetPingHandler(this ж<Conn> Ꮡc, Func<@string, error> h) => websocket_package.SetPingHandler⁔(Ꮡc, h);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Func<@string, error> PongHandler(this ref Conn c) => websocket_package.PongHandler⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetPongHandler(this ref Conn c, Func<@string, error> h) => websocket_package.SetPongHandler⁔(ref c, h);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static net.Conn NetConn(this ref Conn c) => websocket_package.NetConn⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static net.Conn UnderlyingConn(this ref Conn c) => websocket_package.UnderlyingConn⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void EnableWriteCompression(this ref Conn c, bool enable) => websocket_package.EnableWriteCompression⁔(ref c, enable);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetCompressionLevel(this ref Conn c, nint level) => websocket_package.SetCompressionLevel⁔(ref c, level);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static error WriteJSON(this ж<Conn> Ꮡc, any v) => websocket_package.WriteJSON⁔(Ꮡc, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error ReadJSON(this ж<Conn> Ꮡc, any v) => websocket_package.ReadJSON⁔(Ꮡc, v);
}
partial class websocketᴛDialer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<Conn>, ж<http.Response>, error) Dial(this ж<Dialer> Ꮡd, @string urlStr, http.Header requestHeader) => websocket_package.Dial⁔(Ꮡd, urlStr, requestHeader);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<Conn>, ж<http.Response>, error) DialContext(this ж<Dialer> Ꮡd, context.Context ctx, @string urlStr, http.Header requestHeader) => websocket_package.DialContext⁔(Ꮡd, ctx, urlStr, requestHeader);
}
partial class websocketᴛHandshakeError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this HandshakeError e) => websocket_package.Error⁔(e);
}
partial class websocketᴛPreparedMessage {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, slice<byte>, error) frame(this ж<PreparedMessage> Ꮡpm, prepareKey key) => websocket_package.frame⁔(Ꮡpm, key);
}
partial class websocketᴛUpgrader {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (ж<Conn>, error) returnError(this ref Upgrader u, http.ResponseWriter w, ж<http.Request> Ꮡr, nint status, @string reason) => websocket_package.returnError⁔(ref u, w, Ꮡr, status, reason);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string selectSubprotocol(this ref Upgrader u, ж<http.Request> Ꮡr, http.Header responseHeader) => websocket_package.selectSubprotocol⁔(ref u, Ꮡr, responseHeader);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<Conn>, error) Upgrade(this ref Upgrader u, http.ResponseWriter w, ж<http.Request> Ꮡr, http.Header responseHeader) => websocket_package.Upgrade⁔(ref u, w, Ꮡr, responseHeader);
}
partial class websocketᴛflateReadWrapper {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (nint, error) Read(this ref flateReadWrapper r, slice<byte> p) => websocket_package.Read⁔(ref r, p);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error Close(this ref flateReadWrapper r) => websocket_package.Close⁔(ref r);
}
partial class websocketᴛflateWriteWrapper {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this ref flateWriteWrapper w, slice<byte> p) => websocket_package.Write⁔(ref w, p);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error Close(this ref flateWriteWrapper w) => websocket_package.Close⁔(ref w);
}
partial class websocketᴛhttpProxyDialer {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (net.Conn, error) Dial(this ref httpProxyDialer hpd, @string network, @string addr) => websocket_package.Dial⁔(ref hpd, network, addr);
}
partial class websocketᴛjoinReader {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (nint, error) Read(this ref joinReader r, slice<byte> p) => websocket_package.Read⁔(ref r, p);
}
partial class websocketᴛmessageReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this ж<messageReader> Ꮡr, slice<byte> b) => websocket_package.Read⁔(Ꮡr, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref messageReader r) => websocket_package.Close⁔(ref r);
}
partial class websocketᴛmessageWriter {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error endMessage(this ref messageWriter w, error err) => websocket_package.endMessage⁔(ref w, err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error flushFrame(this ref messageWriter w, bool final, slice<byte> extra) => websocket_package.flushFrame⁔(ref w, final, extra);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) ncopy(this ref messageWriter w, nint max) => websocket_package.ncopy⁔(ref w, max);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this ref messageWriter w, slice<byte> p) => websocket_package.Write⁔(ref w, p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) WriteString(this ref messageWriter w, @string p) => websocket_package.WriteString⁔(ref w, p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (int64 nn, error err) ReadFrom(this ref messageWriter w, io.Reader r) => websocket_package.ReadFrom⁔(ref w, r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref messageWriter w) => websocket_package.Close⁔(ref w);
}
partial class websocketᴛnetDialerFunc {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (net.Conn, error) Dial(this netDialerFunc fn, @string network, @string addr) => websocket_package.Dial⁔(fn, network, addr);
}
partial class websocketᴛnetError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref netError e) => websocket_package.Error⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Temporary(this ref netError e) => websocket_package.Temporary⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Timeout(this ref netError e) => websocket_package.Timeout⁔(ref e);
}
partial class websocketᴛprepareConn {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this prepareConn recvᴛ) => websocket_package.Close⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this prepareConn recvᴛ) => websocket_package.LocalAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this prepareConn recvᴛ, slice<byte> b) => websocket_package.Read⁔(recvᴛ, b);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this prepareConn recvᴛ) => websocket_package.RemoteAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this prepareConn recvᴛ, time.Time t) => websocket_package.SetDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this prepareConn recvᴛ, time.Time t) => websocket_package.SetReadDeadline⁔(recvᴛ, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this ref prepareConn pc, slice<byte> p) => websocket_package.Write⁔(ref pc, p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this ref prepareConn pc, time.Time t) => websocket_package.SetWriteDeadline⁔(ref pc, t);
}
partial class websocketᴛproxy_PerHost {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (net.Conn c, error err) Dial(this ref proxy_PerHost p, @string network, @string addr) => websocket_package.Dial⁔(ref p, network, addr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static proxy_Dialer dialerForRequest(this ref proxy_PerHost p, @string host) => websocket_package.dialerForRequest⁔(ref p, host);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddFromString(this ref proxy_PerHost p, @string s) => websocket_package.AddFromString⁔(ref p, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddIP(this ref proxy_PerHost p, net.IP ip) => websocket_package.AddIP⁔(ref p, ip);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddNetwork(this ref proxy_PerHost p, ж<net.IPNet> Ꮡnet) => websocket_package.AddNetwork⁔(ref p, Ꮡnet);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddZone(this ref proxy_PerHost p, @string zone) => websocket_package.AddZone⁔(ref p, zone);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void AddHost(this ref proxy_PerHost p, @string host) => websocket_package.AddHost⁔(ref p, host);
}
partial class websocketᴛproxy_direct {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (net.Conn, error) Dial(this proxy_direct _, @string network, @string addr) => websocket_package.Dial⁔(_, network, addr);
}
partial class websocketᴛproxy_envOnce {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Get(this ж<proxy_envOnce> Ꮡe) => websocket_package.Get⁔(Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void init(this ref proxy_envOnce e) => websocket_package.init⁔(ref e);
}
partial class websocketᴛproxy_socks5 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (net.Conn, error) Dial(this ref proxy_socks5 s, @string network, @string addr) => websocket_package.Dial⁔(ref s, network, addr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error connect(this ref proxy_socks5 s, net.Conn conn, @string target) => websocket_package.connect⁔(ref s, conn, target);
}
partial class websocketᴛtruncWriter {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (nint, error) Write(this ref truncWriter w, slice<byte> p) => websocket_package.Write⁔(ref w, p);
}
partial class websocketᴛwriteHook {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this ref writeHook wh, slice<byte> p) => websocket_package.Write⁔(ref wh, p);
}
// </MethodForwarders>
