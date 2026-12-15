// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.crypto.tls_package;
global using static global::go.crypto.tls_internal_test_package;

// <ImportedTypeAliases>
global using cryptoꓸPrivateKey = object;
global using cryptoꓸPublicKey = object;
using crypto = go.crypto_package;
using exec = go.os.exec_package;
using io = go.io_package;
using net = go.net_package;
using reflect = go.reflect_package;
using testing = go.testing_package;
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static global::go.crypto.tls_test_package;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b41637475616c20737472696e6720226a736f6e3a5c2261637475616c5c22223b20457870656374656420737472696e6720226a736f6e3a5c2265787065637465645c22223b204973556e657870656374656420626f6f6c20226a736f6e3a5c2269735f756e65787065637465645c22223b204572726f7220737472696e6720226a736f6e3a5c226572726f722c6f6d6974656d7074795c22227d", "bogoResults_Tests")]
[assembly: GoDynamicTypeLift("7374727563747b616c676f20737472696e673b206365727420737472696e673b206b657920737472696e677d", "keyPairTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e205b5d627974653b20676f6f6420626f6f6c3b2065787065637465644c656e20696e747d", "paddingTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e20737472696e673b206f757420737472696e677d", "hostnameInSNITestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6d752073796e632e4d757465783b2061646472206e65742e416464723b206368206368616e206e65742e436f6e6e7d", "localListenerᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b73657475702066756e63282a63727970746f2f746c732e436f6e6669672c202a63727970746f2f746c732e436f6e666967293b206578706563746564436c69656e744572726f7220737472696e673b207665726966792066756e63282a74657374696e672e542c20696e742c202a63727970746f2f746c732e436f6e6e656374696f6e5374617465297d", "getClientCertificateTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b73657475702066756e6328636f6e666967202a63727970746f2f746c732e436f6e666967293b2063616c6c6261636b2066756e6328636c69656e7448656c6c6f202a63727970746f2f746c732e436c69656e7448656c6c6f496e666f2920282a63727970746f2f746c732e436f6e6669672c206572726f72293b206572726f72537562737472696e6720737472696e673b207665726966792066756e6328636f6e666967202a63727970746f2f746c732e436f6e66696729206572726f727d", "getConfigForClientTestsᴛ1")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<global::go.crypto.tls_package.AlertError, error>]
[assembly: GoImplement<global::go.crypto.tls_package.Conn, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<global::go.crypto.tls_package.Conn, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<global::go.crypto.tls_package.SessionState, global::go.crypto.tls_package.handshakeMessage>(Pointer = true)]
[assembly: GoImplement<global::go.crypto.tls_package.alert, error>]
[assembly: GoImplement<go.crypto.ecdsa_package.PrivateKey, crypto_package.Signer>(Pointer = true)]
[assembly: GoImplement<go.crypto.rsa_package.PrivateKey, crypto_package.Signer>(Pointer = true)]
[assembly: GoImplement<hash_package.Hash, global::go.crypto.tls_package.transcriptHash>]
[assembly: GoImplement<net_package.Conn, io_package.Reader>]
[assembly: GoImplement<os_package.File, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<testing_package.B, testing_package.TB>(Pointer = true)]
[assembly: GoImplement<testing_package.T, testing_package.TB>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.CertificateRequestInfo))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.CipherSuite))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.ClientHelloInfo))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.ClientSessionState))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.Config))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.Conn))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.ConnectionState))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.ECHRejectionError))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.QUICConfig))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.QUICConn))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.SessionState))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.certificateMsg))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.certificateMsgTLS13))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.certificateRequestMsg))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.certificateRequestMsgTLS13))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.certificateStatusMsg))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.certificateVerifyMsg))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.cipherSuite))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.cipherSuiteTLS13))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.clientHelloMsg))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.clientKeyExchangeMsg))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.encryptedExtensionsMsg))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.finishedMsg))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.keyUpdateMsg))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.lruSessionCache))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.lruSessionCacheEntry))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.newSessionTicketMsg))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.newSessionTicketMsgTLS13))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.quicState))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.serverHandshakeState))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.serverHandshakeStateTLS13))]
[assembly: GoFieldAccess(typeof(global::go.crypto.tls_package.serverHelloMsg))]
[assembly: GoFieldAccess(typeof(go.crypto.ecdsa_package.PrivateKey))]
[assembly: GoFieldAccess(typeof(go.crypto.elliptic_package.CurveParams))]
[assembly: GoFieldAccess(typeof(go.crypto.rsa_package.PrivateKey))]
[assembly: GoFieldAccess(typeof(go.crypto.x509_package.Certificate))]
[assembly: GoFieldAccess(typeof(go.encoding.pem_package.Block))]
[assembly: GoFieldAccess(typeof(go.os.exec_package.Cmd))]
[assembly: GoFieldAccess(typeof(net_package.OpError))]
[assembly: GoFieldAccess(typeof(net_package.TCPAddr))]
[assembly: GoFieldAccess(typeof(time_package.Timer))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
// </GoSourcePositionMaps>

namespace go.crypto;

[GoPackage("tls_test")]
public static partial class tls_test_package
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
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.crypto.tls_package));
    }
}
