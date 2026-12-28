namespace go;

using bufio = bufio_package;
using cipher = crypto.cipher_package;
using tls = crypto.tls_package;
using x509 = crypto.x509_package;
using sql = database.sql_package;
using driver = database.sql.driver_package;
// import _ "debug/buildinfo" (init forced in ImportInitializers)
using fmt = fmt_package;
// import _ "go/build" (init forced in ImportInitializers)
using Δio = io_package;
// import _ "math" (init forced in ImportInitializers)
using big = global::go.math.big_package;
using multipart = mime.multipart_package;
using Δnet = net_package;
using http = global::go.net.http_package;
using url = global::go.net.url_package;
// import _ "os" (init forced in ImportInitializers)
using strings = strings_package;
using syscall = syscall_package;
using time = time_package;
// import _ "unsafe" (nothing to initialize)
using crypto;
using database;
using database.sql;
using global::go.math;
using global::go.net;
using mime;

partial class main_package {

[GoLazy] partial class lazyᴛlibraryNames { internal static slice<test> libraryNames = [
    new("bytes.Repeat", testBytesRepeat),
    new("crypto/tls.aeadAESGCMTLS13", testCryptoTlsAeadAESGCMTLS13),
    new("crypto/tls.errNoCertificates", testCryptoTlsErrNoCertificates),
    new("crypto/tls.defaultCipherSuitesTLS13", testCryptoTlsDefaultCipherSuitesTLS13),
    new("crypto/tls.defaultCipherSuitesTLS13NoAES", testCryptoTlsDefaultCipherSuitesTLS13NoAES),
    new("crypto/x509.systemRoots", testCryptoX509SystemRoots),
    new("database/sql.convertAssign", testDatabaseSqlConvertAssign),
    new("database/sql.drivers", testDatabaseSqlDrivers),
    new("debug/buildinfo.errNotGoExe", testDebugBuildinfoErrNotGoExe),
    new("go/build.defaultToolTags", testGoBuildDefaultToolTags),
    new("go/build.defaultReleaseTags", testGoBuildDefaultReleaseTags),
    new("go/build.parseFileHeader", testGoBuildParseFileHeader),
    new("go/build.readComments", testGoBuildReadComments),
    new("internal/poll.IsPollDescriptor", testInternalPollIsPollDescriptor),
    new("math/big.addVW", testMathBigAddVW),
    new("math/big.subVW", testMathBigSubVW),
    new("math/big.addVV", testMathBigAddVV),
    new("math/big.subVV", testMathBigSubVV),
    new("math/big.shlVU", testMathBigShlVU),
    new("math/big.mulAddVWW", testMathBigMulAddVWW),
    new("math/big.addMulVVW", testMathBigAddMulVVW),
    new("math.Float32bits", testMathFloat32bits),
    new("net.isDomainName", testNetIsDomainName),
    new("net.defaultNS", testNetDefaultNS),
    new("net/http.cloneURLValues", testNetHttpCloneURLValues),
    new("net/http.cloneURL", testNetHttpCloneURL),
    new("net/http.cloneMultipartForm", testNetHttpCloneMultipartForm),
    new("net/http.cloneMultipartFileHeader", testNetHttpCloneMultipartFileHeader),
    new("net/http.cloneOrMakeHeader", testNetHttpCloneOrMakeHeader),
    new("net/http.parseBasicAuth", testNetHttpParseBasicAuth),
    new("net/http.readRequest", testNetHttpReadRequest),
    new("net/http.(*Transport).RoundTrip", testNetHttpTransportRoundTrip),
    new("net/http.cloneTLSConfig", testNetHttpCloneTLSConfig),
    new("net.loopbackIP", testNetLoopbackIP),
    new("net.ipToSockaddr", testNetIpToSockaddr),
    new("net.listenerBacklog", testNetListenerBacklog),
    new("net/url.(*URL).setPath", testNetUrlURLSetPath),
    new("time.now", testTimeNow),
    new("time.nextStdChunk", testTimeNextStdChunk),
    new("syscall.runtime_BeforeFork", testSyscallRuntimeBeforeFork)
]; }

/*linkname*/ internal static partial slice<byte> bytesRepeat(slice<byte> b, nint count) {
    return global::go.bytes_package.Repeat(b, count);
}

internal static void testBytesRepeat() {
    fmt.Println((@string)bytesRepeat(slice<byte>("ab"u8), 3));
}

/*linkname*/ internal static partial cipher.AEAD cryptoTlsAeadAESGCMTLS13(slice<byte> key, slice<byte> nonceMask) {
    return tls.GoLinknameAeadAESGCMTLS13(key, nonceMask);
}

internal static partial void testCryptoTlsAeadAESGCMTLS13() {
    var a = cryptoTlsAeadAESGCMTLS13(new slice<byte>(16), new slice<byte>(12));
    fmt.Printf("%d %d %x\n"u8, a.NonceSize(), a.Overhead(), a.Seal(default, new slice<byte>(a.NonceSize()), slice<byte>("hello"u8), default));
}

internal static error cryptoTlsErrNoCertificates { get => global::go.crypto.tls_package.errNoCertificates; set => global::go.crypto.tls_package.errNoCertificates = value; }

internal static void testCryptoTlsErrNoCertificates() {
    fmt.Println(cryptoTlsErrNoCertificates);
}

internal static slice<uint16> cryptoTlsDefaultCipherSuitesTLS13 { get => global::go.crypto.tls_package.defaultCipherSuitesTLS13; set => global::go.crypto.tls_package.defaultCipherSuitesTLS13 = value; }

internal static void testCryptoTlsDefaultCipherSuitesTLS13() {
    fmt.Println(len(cryptoTlsDefaultCipherSuitesTLS13));
    cryptoTlsDefaultCipherSuitesTLS13 = cryptoTlsDefaultCipherSuitesTLS13[..1];
    fmt.Println(len(cryptoTlsDefaultCipherSuitesTLS13));
}

internal static slice<uint16> cryptoTlsDefaultCipherSuitesTLS13NoAES { get => global::go.crypto.tls_package.defaultCipherSuitesTLS13NoAES; set => global::go.crypto.tls_package.defaultCipherSuitesTLS13NoAES = value; }

internal static void testCryptoTlsDefaultCipherSuitesTLS13NoAES() {
    fmt.Println(cryptoTlsDefaultCipherSuitesTLS13NoAES);
}

internal static ж<x509.CertPool> cryptoX509SystemRoots { get => global::go.crypto.x509_package.systemRoots; set => global::go.crypto.x509_package.systemRoots = value; }

internal static void testCryptoX509SystemRoots() {
    fmt.Println(cryptoX509SystemRoots == nil);
    cryptoX509SystemRoots = x509.NewCertPool();
    fmt.Println(cryptoX509SystemRoots != nil);
}

/*linkname*/ internal static partial error databaseSqlConvertAssign(any dest, any src) {
    return sql.convertAssign(dest, src);
}

internal static void testDatabaseSqlConvertAssign() {
    ref var n = ref heap(new nint(), out var Ꮡn);
    var err = databaseSqlConvertAssign(Ꮡn, "42");
    fmt.Println(n, err);
    err = databaseSqlConvertAssign(Ꮡn, "x");
    fmt.Println(n, err);
}

partial struct drv {
}

internal static (driver.Conn, error) Open(this drv _Δp0, @string _Δp1) { return (default, default); }

internal static map<@string, driver.Driver> databaseSqlDrivers { get => global::go.database.sql_package.drivers; set => global::go.database.sql_package.drivers = value; }

internal static void testDatabaseSqlDrivers() {
    sql.Register("d1", new drv());
    fmt.Println(len(databaseSqlDrivers), databaseSqlDrivers["d1"] != nil);
    delete(databaseSqlDrivers, "d1"u8);
    fmt.Println(sql.Drivers());
}

internal static error debugBuildinfoErrNotGoExe { get => global::go.debug.buildinfo_package.errNotGoExe; set => global::go.debug.buildinfo_package.errNotGoExe = value; }

internal static void testDebugBuildinfoErrNotGoExe() {
    fmt.Println(debugBuildinfoErrNotGoExe);
}

internal static slice<@string> goBuildDefaultToolTags { get => global::go.go.build_package.defaultToolTags; set => global::go.go.build_package.defaultToolTags = value; }

internal static void testGoBuildDefaultToolTags() {
    fmt.Println(goBuildDefaultToolTags != nil || len(goBuildDefaultToolTags) == 0);
}

internal static slice<@string> goBuildDefaultReleaseTags { get => global::go.go.build_package.defaultReleaseTags; set => global::go.go.build_package.defaultReleaseTags = value; }

internal static void testGoBuildDefaultReleaseTags() {
    fmt.Println(len(goBuildDefaultReleaseTags), goBuildDefaultReleaseTags[len(goBuildDefaultReleaseTags) - 1]);
}

/*linkname*/ internal static partial (slice<byte>, slice<byte>, bool, error) goBuildParseFileHeader(slice<byte> _) {
    var (ᴛ1, ᴛ2, ᴛ3, ᴛ4) = global::go.go.build_package.parseFileHeader(_);
    return (ᴛ1, ᴛ2, ᴛ3, ᴛ4);
}

internal static void testGoBuildParseFileHeader() {
    var (a, b, c, d) = goBuildParseFileHeader(slice<byte>("// x\n\n//go:build linux\n\npackage p\n"u8));
    fmt.Printf("%q %q %v %v\n"u8, a, b, c, d);
}

/*linkname*/ internal static partial (slice<byte>, error) goBuildReadComments(Δio.Reader _) {
    var (ᴛ1, ᴛ2) = global::go.go.build_package.readComments(_);
    return (ᴛ1, ᴛ2);
}

internal static void testGoBuildReadComments() {
    var (a, err) = goBuildReadComments(new strings_ReaderжReader(strings.NewReader("// x\n/* y */ package p\nvar a int\n")));
    fmt.Printf("%q %v\n"u8, a, err);
}

/*linkname*/ internal static partial bool internalPollIsPollDescriptor(uintptr fd) {
    return global::go.@internal.poll_package.IsPollDescriptor((uintptr)fd);
}

internal static void testInternalPollIsPollDescriptor() {
    fmt.Println(internalPollIsPollDescriptor(1));
}

/*linkname*/ internal static partial big.Word /*c*/ mathBigAddVW(slice<big.Word> z, slice<big.Word> x, big.Word y) {
    return big.GoLinknameAddVW(z, x, y);
}

internal static void testMathBigAddVW() {
    var z = new slice<big.Word>(2);
    big.Word c = mathBigAddVW(z, [~((big.Word)((big.Word)0)), 1], 5);
    fmt.Println(z, c);
}

/*linkname*/ internal static partial big.Word /*c*/ mathBigSubVW(slice<big.Word> z, slice<big.Word> x, big.Word y) {
    return big.GoLinknameSubVW(z, x, y);
}

internal static void testMathBigSubVW() {
    var z = new slice<big.Word>(2);
    big.Word c = mathBigSubVW(z, [0, 1], 5);
    fmt.Println(z, c);
}

/*linkname*/ internal static partial big.Word /*c*/ mathBigAddVV(slice<big.Word> z, slice<big.Word> x, slice<big.Word> y) {
    return big.GoLinknameAddVV(z, x, y);
}

internal static void testMathBigAddVV() {
    var z = new slice<big.Word>(2);
    big.Word c = mathBigAddVV(z, [1, ~((big.Word)((big.Word)0))], [3, 4]);
    fmt.Println(z, c);
}

/*linkname*/ internal static partial big.Word /*c*/ mathBigSubVV(slice<big.Word> z, slice<big.Word> x, slice<big.Word> y) {
    return big.GoLinknameSubVV(z, x, y);
}

internal static void testMathBigSubVV() {
    var z = new slice<big.Word>(2);
    big.Word c = mathBigSubVV(z, [1, 2], [3, 4]);
    fmt.Println(z, c);
}

/*linkname*/ internal static partial big.Word /*c*/ mathBigShlVU(slice<big.Word> z, slice<big.Word> x, nuint s) {
    return big.GoLinknameShlVU(z, x, s);
}

internal static void testMathBigShlVU() {
    var z = new slice<big.Word>(2);
    big.Word c = mathBigShlVU(z, [~((big.Word)((big.Word)0)), 2], 3);
    fmt.Println(z, c);
}

/*linkname*/ internal static partial big.Word /*c*/ mathBigMulAddVWW(slice<big.Word> z, slice<big.Word> x, big.Word y, big.Word r) {
    return big.GoLinknameMulAddVWW(z, x, y, r);
}

internal static void testMathBigMulAddVWW() {
    var z = new slice<big.Word>(2);
    big.Word c = mathBigMulAddVWW(z, [~((big.Word)((big.Word)0)), 2], 3, 7);
    fmt.Println(z, c);
}

/*linkname*/ internal static partial big.Word /*c*/ mathBigAddMulVVW(slice<big.Word> z, slice<big.Word> x, big.Word y) {
    return big.GoLinknameAddMulVVW(z, x, y);
}

internal static void testMathBigAddMulVVW() {
    var z = slice<big.Word>([1, 2]);
    big.Word c = mathBigAddMulVVW(z, [~((big.Word)((big.Word)0)), 2], 3);
    fmt.Println(z, c);
}

/*linkname*/ internal static partial uint32 mathFloat32bits(float32 f) {
    return global::go.math_package.Float32bits(f);
}

internal static void testMathFloat32bits() {
    fmt.Println(mathFloat32bits(1.5F));
}

/*linkname*/ internal static partial bool netIsDomainName(@string domain) {
    return Δnet.isDomainName(domain);
}

internal static void testNetIsDomainName() {
    fmt.Println(netIsDomainName("a.example"), netIsDomainName("a..b"));
}

internal static slice<@string> netDefaultNS { get => global::go.net_package.defaultNS; set => global::go.net_package.defaultNS = value; }

internal static void testNetDefaultNS() {
    fmt.Println(netDefaultNS);
    netDefaultNS = ["dns.test:53"];
    fmt.Println(netDefaultNS);
}

/*linkname*/ internal static partial url.Values netHttpCloneURLValues(url.Values v) {
    return http.cloneURLValues(v);
}

internal static void testNetHttpCloneURLValues() {
    var a = new url.Values(new map<@string, slice<@string>>{["a"] = ["1"]});
    var b = netHttpCloneURLValues(a);
    b["a"][0] = "2";
    fmt.Println(a, b);
}

/*linkname*/ internal static partial ж<url.URL> netHttpCloneURL(ж<url.URL> u) {
    return http.cloneURL(u);
}

internal static void testNetHttpCloneURL() {
    var (a, _) = url.Parse("http://u:p@h/x");
    var b = netHttpCloneURL(a);
    b.Host = "z";
    fmt.Println(a.OrTypedNil(), b.OrTypedNil());
}

/*linkname*/ internal static partial ж<multipart.Form> netHttpCloneMultipartForm(ж<multipart.Form> f) {
    return http.cloneMultipartForm(f);
}

internal static void testNetHttpCloneMultipartForm() {
    var a = Ꮡ(new multipart.Form(Value: new map<@string, slice<@string>>{["a"] = ["1"]}));
    var b = netHttpCloneMultipartForm(a);
    (~b).Value["a"][0] = "2";
    fmt.Println((~a).Value, (~b).Value);
}

/*linkname*/ internal static partial ж<multipart.FileHeader> netHttpCloneMultipartFileHeader(ж<multipart.FileHeader> fh) {
    return http.cloneMultipartFileHeader(fh);
}

internal static void testNetHttpCloneMultipartFileHeader() {
    var a = Ꮡ(new multipart.FileHeader(Filename: "f"));
    var b = netHttpCloneMultipartFileHeader(a);
    b.Filename = "g";
    var evalᴛ1 = netHttpCloneMultipartFileHeader(nil);
    fmt.Println(a.Filename, b.Filename, evalᴛ1 == nil);
}

/*linkname*/ internal static partial http.Header netHttpCloneOrMakeHeader(http.Header hdr) {
    return http.cloneOrMakeHeader(hdr);
}

internal static void testNetHttpCloneOrMakeHeader() {
    fmt.Println(netHttpCloneOrMakeHeader(default) != nil, netHttpCloneOrMakeHeader(new http.Header(new map<@string, slice<@string>>{["A"] = ["1"]})));
}

/*linkname*/ internal static partial (@string username, @string password, bool ok) netHttpParseBasicAuth(@string auth) {
    var (ᴛ1, ᴛ2, ᴛ3) = http.parseBasicAuth(auth);
    return (ᴛ1, ᴛ2, ᴛ3);
}

internal static void testNetHttpParseBasicAuth() {
    var (ᴛ1, ᴛ2, ᴛ3) = netHttpParseBasicAuth("Basic dTpw");
    fmt.Println(ᴛ1, ᴛ2, ᴛ3);
}

/*linkname*/ internal static partial (ж<http.Request> req, error err) netHttpReadRequest(ж<bufio.Reader> b) {
    var (ᴛ1, ᴛ2) = http.readRequest(b);
    return (ᴛ1, ᴛ2);
}

internal static void testNetHttpReadRequest() {
    var (r, err) = netHttpReadRequest(bufio.NewReader(new strings_ReaderжReader(strings.NewReader("GET /x HTTP/1.1\r\nHost: h\r\n\r\n"))));
    fmt.Println(r.Method, r.URL.OrTypedNil(), r.Host, r.Header, err);
}

/*linkname*/ internal static partial (ж<http.Response>, error) netHttpTransportRoundTrip(ж<http.Transport> t, ж<http.Request> req) {
    var (ᴛ1, ᴛ2) = http.GoLinknameRoundTrip(t, req);
    return (ᴛ1, ᴛ2);
}

internal static void testNetHttpTransportRoundTrip() {
    var (r, _) = http.NewRequest("GET", "zz://h/", default);
    var (_, err) = netHttpTransportRoundTrip(Ꮡ(new http.Transport()), r);
    fmt.Println(err);
}

/*linkname*/ internal static partial ж<tls.Config> netHttpCloneTLSConfig(ж<tls.Config> cfg) {
    return http.cloneTLSConfig(cfg);
}

internal static void testNetHttpCloneTLSConfig() {
    var a = Ꮡ(new tls.Config(ServerName: "a"));
    var b = netHttpCloneTLSConfig(a);
    b.ServerName = "b";
    var evalᴛ1 = netHttpCloneTLSConfig(nil);
    fmt.Println(a.ServerName, b.ServerName, evalᴛ1 != nil);
}

/*linkname*/ internal static partial Δnet.IP netLoopbackIP(@string net) {
    return Δnet.loopbackIP(net);
}

internal static void testNetLoopbackIP() {
    fmt.Println(netLoopbackIP("tcp4"), netLoopbackIP("tcp6"));
}

/*linkname*/ internal static partial (syscall.Sockaddr, error) netIpToSockaddr(nint family, Δnet.IP ip, nint port, @string zone) {
    var (ᴛ1, ᴛ2) = Δnet.ipToSockaddr(family, ip, port, zone);
    return (ᴛ1, ᴛ2);
}

internal static void testNetIpToSockaddr() {
    var (s, err) = netIpToSockaddr(syscall.AF_INET, Δnet.IPv4(1, 2, 3, 4), 80, "");
    fmt.Println(s._<ж<syscall.SockaddrInet4>>().Port, s._<ж<syscall.SockaddrInet4>>().Addr.Clone(), err);
}

/*linkname*/ internal static partial nint netListenerBacklog() {
    return Δnet.listenerBacklog();
}

internal static void testNetListenerBacklog() {
    fmt.Println(netListenerBacklog() > 0);
}

/*linkname*/ internal static partial error netUrlURLSetPath(ж<url.URL> u, @string p) {
    return url.GoLinknameSetPath(u, p);
}

internal static void testNetUrlURLSetPath() {
    var u = Ꮡ(new url.URL());
    var err = netUrlURLSetPath(u, "/a%2fb");
    fmt.Println(u.Path, u.RawPath, err);
    fmt.Println(netUrlURLSetPath(u, "%zz"));
}

/*linkname*/ internal static partial (int64 sec, int32 nsec, int64 mono) timeNow() {
    var (ᴛ1, ᴛ2, ᴛ3) = time.GoLinknameNow();
    return (ᴛ1, ᴛ2, ᴛ3);
}

internal static void testTimeNow() {
    var (s, n, m) = timeNow();
    var t = time.Now();
    fmt.Println(t.Unix() - s < 3, n >= 0, m > 0);
}

/*linkname*/ internal static partial (@string prefix, nint std, @string suffix) timeNextStdChunk(@string layout) {
    var (ᴛ1, ᴛ2, ᴛ3) = time.nextStdChunk(layout);
    return (ᴛ1, ᴛ2, ᴛ3);
}

internal static void testTimeNextStdChunk() {
    var (ᴛ4, ᴛ5, ᴛ6) = timeNextStdChunk("a 2006-01");
    fmt.Println(ᴛ4, ᴛ5, ᴛ6);
}

internal static void syscallRuntimeBeforeFork() {
    throw panic("go2cs: syscallRuntimeBeforeFork pulls syscall.runtime_BeforeFork through //go:linkname, and go2cs has no body for it: a .NET process cannot go on in a child that it forked; os/exec starts a program");
}

internal static void testSyscallRuntimeBeforeFork() {
    fmt.Println("not called");
    if (len(fmt.Sprint()) > 0) {
        syscallRuntimeBeforeFork();
    }
}

} // end main_package
