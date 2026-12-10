// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
global using TestPolicyECH_keys = go.slice<global::go.crypto.tls_package.EncryptedClientHelloKey>;

namespace go.crypto;

using bytes = bytes_package;
using context = context_package;
using crypto = crypto_package;
using ecdh = go.crypto.ecdh_package;
using elliptic = go.crypto.elliptic_package;
using hpke = go.crypto.hpke_package;
using fips140tls = go.crypto.tls.@internal.fips140tls_package;
using Δx509 = go.crypto.x509_package;
using errors = errors_package;
using fmt = fmt_package;
using testenv = go.@internal.testenv_package;
using io = io_package;
using os = os_package;
using slices = slices_package;
using strings = strings_package;
using testing = testing_package;
using time = time_package;
using cryptobyte = vendor.golang.org.x.crypto.cryptobyte_package;
using MethodImplAttribute = global::System.Runtime.CompilerServices.MethodImplAttribute;
using MethodImplOptions = global::System.Runtime.CompilerServices.MethodImplOptions;
using ecdsa = go.crypto.ecdsa_package;
using exec = go.os.exec_package;
using go.@internal;
using go.crypto;
using go.crypto.tls.@internal;
using go.os;
using net = net_package;
using static go.crypto.tls_package;
using vendor.golang.org.x.crypto;

partial class tls_internal_test_package {

internal static void setPolicy(ж<testing.T> t, @string kex, @string auth) {
    t.Helper();
    if (kex != "all"u8 && kex != "no256ecc"u8 && kex != "pq"u8) {
        t.Fatalf("unknown policy %q", kex);
    }
    // tlsauth=pq is refused at startup without ML-DSA.
    if (auth != "all"u8 && auth != "no256ecc"u8) {
        t.Fatalf("unknown policy %q", auth);
    }
    @string oldKex = kexPolicy;
    @string oldAuth = authPolicy;
    (kexPolicy, authPolicy) = (kex, auth);
    t.Cleanup([GoFunc("setPolicy.func1")] () => {
        (kexPolicy, authPolicy) = (oldKex, oldAuth);
    });
}

internal static global::go.crypto.tls_package.Certificate policyTestCert(slice<byte> der, cryptoꓸPrivateKey key) {
    var (leaf, err) = Δx509.ParseCertificate(der);
    if (err != nil) {
        throw panic(err);
    }
    return new Certificate(ΔCertificate: [der], PrivateKey: key, Leaf: leaf);
}

internal static global::go.crypto.tls_package.Certificate testRSA2048Cert;
internal static void initᴛtestRSA2048Cert() { testRSA2048Cert = policyTestCert(testRSA2048Certificate, testRSA2048PrivateKey.OrTypedNil()); }
internal static readonly ж<global::go.crypto.tls_package.Certificate> ᏑtestECDSAP256Cert = new StaticBox<global::go.crypto.tls_package.Certificate>(default(global::go.crypto.tls_package.Certificate));
internal static ref global::go.crypto.tls_package.Certificate testECDSAP256Cert => ref ((StaticBox<global::go.crypto.tls_package.Certificate>)ᏑtestECDSAP256Cert).ValueSlot;
internal static void initᴛtestECDSAP256Cert() { testECDSAP256Cert = policyTestCert(testP256Certificate, testP256PrivateKey.OrTypedNil()); }
internal static global::go.crypto.tls_package.Certificate testEd25519Cert;
internal static void initᴛtestEd25519Cert() { testEd25519Cert = policyTestCert(testEd25519Certificate, testEd25519PrivateKey); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string p384ˢ => ref p384ˢᵇ;
private static readonly @string p384ˢᵇ = "P384"u8;

internal static global::go.crypto.tls_package.Certificate newECDSAP384Cert(ж<testing.T> t) {
    var c = fipsCert(t, p384ˢ, fipsECDSAKey(t, elliptic.P384()).OrTypedNil(), nil, (nint)((nint)fipsCertLeaf | (nint)fipsCertFIPSOK));
    return new Certificate(ΔCertificate: [c.der], PrivateKey: c.key, Leaf: c.cert);
}

// Hoisted Go string constant (single allocation; Go keeps it in RODATA)
internal static ref readonly @string sentinelᶜ1 => ref sentinelᶜ1ᵇ;
private static readonly @string sentinelᶜ1ᵇ = "SENTINEL\n"u8;

// policyHandshake is testHandshake, except that it returns the error of a
// TLS 1.3 client that learns its certificate was rejected, rather than
// failing the test.
internal static partial (global::go.crypto.tls_package.ConnectionState serverState, global::go.crypto.tls_package.ConnectionState clientState, error err) policyHandshake(ж<testing.T> t, ж<global::go.crypto.tls_package.Config> clientConfig, ж<global::go.crypto.tls_package.Config> serverConfig) {
    global::go.crypto.tls_package.ConnectionState serverState = default;
    global::go.crypto.tls_package.ConnectionState clientState = default;
    error err = default;

    @string sentinel = sentinelᶜ1;
    var (c, s) = localPipe(new tls_test_package.testing_TжTB(t));
    var errChan = new channel<error>(1);
    var cʗ1 = c;
    var errChanʗ1 = errChan;
    goǃ([GoFunc("policyHandshake.func1")] () => { GoFrame ᒐ = default; try {
        var cli = Client(cʗ1, clientConfig);
        var errΔ1 = cli.Handshake();
        if (errΔ1 != nil) {
            var evalᴛ1 = fmt.Errorf("client: %v"u8, errΔ1);
            errChanʗ1.ᐸꟷ(evalᴛ1);
            cʗ1.Close();
            return;
        }
        clientState = cli.ConnectionState();
        (var buf, errΔ1) = io.ReadAll(new tls_test_package.tls_ConnжReader(cli));
        if (errΔ1 != nil) {
            if (serverConfig.Value.ClientAuth != NoClientCert && clientState.Version == VersionTLS13) {
                // In TLS 1.3, client certificates are sent after the server's
                // handshake has completed, and the client only learns about it
                // reading the alert after the handshake.
                var evalᴛ2 = fmt.Errorf("client (from Read): %v"u8, errΔ1);
                errChanʗ1.ᐸꟷ(evalᴛ2);
                cʗ1.Close();
                return;
            } else {
                t.Errorf("failed to call cli.Read: %v", errΔ1);
            }
        }
        var errChanʗ2 = errChanʗ1;
        defer([GoFunc("policyHandshake.func1.1")] () => {
            errChanʗ2.ᐸꟷ(default);
        }, ref ᒐ);
        @string got = (@string)buf; if (got != sentinel) {
            t.Errorf("read %q from TLS connection, but expected %q", got, sentinel);
        }
        // We discard the error because after ReadAll returns the server must
        // have already closed the connection. Sending data (the closeNotify
        // alert) can cause a reset, that will make Close return an error.
        cli.Close();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    var server = Server(s, serverConfig);
    err = server.Handshake();
    if (err == nil) {
        serverState = server.ConnectionState();
        var (_, errΔ2) = io.WriteString(new tls_test_package.tls_ConnжWriter(server), sentinel); if (errΔ2 != nil) {
            t.Errorf("failed to call server.Write: %v", errΔ2);
        }
        var errΔ3 = server.Close(); if (errΔ3 != nil) {
            t.Errorf("failed to call server.Close: %v", errΔ3);
        }
    } else {
        err = fmt.Errorf("server: %v"u8, err);
        s.Close();
    }
    err = errors.Join(err, ᐸꟷ(errChan));
    return (serverState, clientState, err);
}

internal partial struct TestPolicyCurves_tests /*dyn*/ {
    internal @string kex, auth;
    internal uint16 version;
    internal slice<global::go.crypto.tls_package.CurveID> want;
}

public static void TestPolicyCurves(ж<testing.T> t) {
    var all = slice<global::go.crypto.tls_package.CurveID>([X25519MLKEM768, SecP256r1MLKEM768, SecP384r1MLKEM1024,
        CurveP384, CurveP521, X25519, CurveP256]);
    var tests = slice<TestPolicyCurves_tests>([
        new("all", "all", VersionTLS13, all),
        new("no256ecc", "all", VersionTLS13, [X25519MLKEM768, SecP256r1MLKEM768,
            SecP384r1MLKEM1024, CurveP384, CurveP521]),
        new("no256ecc", "all", VersionTLS12, [CurveP384, CurveP521]),
        new("pq", "all", VersionTLS13, [X25519MLKEM768, SecP256r1MLKEM768,
            SecP384r1MLKEM1024]),
        new("pq", "all", VersionTLS12, [])
    ]);
    foreach (var (_, vᴛ1) in range(tests)) {
        ref var test = ref heap(new TestPolicyCurves_tests(), out var Ꮡtest);
        test = vᴛ1;

        var evalᴛ1 = VersionName(test.version);
        var allʗ1 = all;
        var testʗ1 = test;
        t.Run(fmt.Sprintf("tlskex=%s/tlsauth=%s/%s"u8, test.kex, test.auth, evalᴛ1), [GoFunc("TestPolicyCurves.func1")] (ж<testing.T> tΔ1) => {
            setPolicy(tΔ1, testʗ1.kex, testʗ1.auth);
            var want = slices.DeleteFunc(slices.Clone<slice<global::go.crypto.tls_package.CurveID>, global::go.crypto.tls_package.CurveID>(testʗ1.want), [GoFunc("TestPolicyCurves.func1.1")] (global::go.crypto.tls_package.CurveID c) => fips140tls.Required() && c == X25519);
            // The policy is a filter, so it applies to CurvePreferences, too.
            var config = Ꮡ(new Config(CurvePreferences: allʗ1));
            var got = config.curvePreferences(testʗ1.version); if (!slices.Equal<slice<global::go.crypto.tls_package.CurveID>, global::go.crypto.tls_package.CurveID>(got, want)) {
                tΔ1.Errorf("got curves %v, want %v", got, want);
            }
        });
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object theListsAreDifferentInˢ = (@string)"the lists are different in TLS FIPS mode"u8;
internal static ref readonly @string no256eccˢ => ref no256eccˢᵇ;
private static readonly @string no256eccˢᵇ = "no256ecc"u8;

internal partial struct TestPolicySignatureAlgorithms_tests /*dyn*/ {
    internal @string kex, auth;
    internal uint16 version;
    internal slice<global::go.crypto.tls_package.SignatureScheme> want;
}

public static void TestPolicySignatureAlgorithms(ж<testing.T> t) {
    if (fips140tls.Required()) {
        t.Skip(theListsAreDifferentInˢ);
    }
    var tls13 = slice<global::go.crypto.tls_package.SignatureScheme>([PSSWithSHA256, ECDSAWithP256AndSHA256,
        Ed25519, PSSWithSHA384, PSSWithSHA512, ECDSAWithP384AndSHA384, ECDSAWithP521AndSHA512]);
    var tls12 = slice<global::go.crypto.tls_package.SignatureScheme>([PSSWithSHA256, ECDSAWithP256AndSHA256, Ed25519, PSSWithSHA384,
        PSSWithSHA512, PKCS1WithSHA256, PKCS1WithSHA384, PKCS1WithSHA512,
        ECDSAWithP384AndSHA384, ECDSAWithP521AndSHA512]);
    var tests = slice<TestPolicySignatureAlgorithms_tests>([
        new("all", "all", VersionTLS13, tls13),
        new("all", "all", VersionTLS12, tls12),
        new("all", "no256ecc", VersionTLS13, [PSSWithSHA256,
            PSSWithSHA384, PSSWithSHA512, ECDSAWithP384AndSHA384, ECDSAWithP521AndSHA512]),
        // Before TLS 1.3, ECDSAWithP256AndSHA256 is not tied to P-256.
        new("all", "no256ecc", VersionTLS12, [PSSWithSHA256, ECDSAWithP256AndSHA256,
            PSSWithSHA384, PSSWithSHA512, PKCS1WithSHA256, PKCS1WithSHA384, PKCS1WithSHA512,
            ECDSAWithP384AndSHA384, ECDSAWithP521AndSHA512]),
        // tlskex does not affect authentication.
        new("pq", "all", VersionTLS13, tls13)
    ]);
    foreach (var (_, vᴛ1) in range(tests)) {
        ref var test = ref heap(new TestPolicySignatureAlgorithms_tests(), out var Ꮡtest);
        test = vᴛ1;

        var evalᴛ1 = VersionName(test.version);
        var testʗ1 = test;
        t.Run(fmt.Sprintf("tlskex=%s/tlsauth=%s/%s"u8, test.kex, test.auth, evalᴛ1), [GoFunc("TestPolicySignatureAlgorithms.func1")] (ж<testing.T> tΔ1) => {
            setPolicy(tΔ1, testʗ1.kex, testʗ1.auth);
            var got = supportedSignatureAlgorithms(testʗ1.version); if (!slices.Equal<slice<global::go.crypto.tls_package.SignatureScheme>, global::go.crypto.tls_package.SignatureScheme>(got, testʗ1.want)) {
                tΔ1.Errorf("got signature algorithms %v, want %v", got, testʗ1.want);
            }
        });
    }

    // A P-384 key can sign with ECDSAWithP256AndSHA256 in TLS 1.2.
    setPolicy(t, allˢ, no256eccˢ);
    var sigAlgs = slice<global::go.crypto.tls_package.SignatureScheme>([ECDSAWithP256AndSHA256]);
    ref var testECDSAP384Cert = ref heap<global::go.crypto.tls_package.Certificate>(newECDSAP384Cert(t), out var ᏑtestECDSAP384Cert);
    {
        var (got, err) = selectSignatureScheme(VersionTLS12, ᏑtestECDSAP384Cert, sigAlgs); if (err != nil || got != ECDSAWithP256AndSHA256) {
            t.Errorf("selected %v, %v for a P-384 key in TLS 1.2, want ECDSAWithP256AndSHA256", got, err);
        }
    }

    // SHA-1 is left to the tlssha1 GODEBUG setting.
    t.Setenv(godebugˢ, tlssha11ˢ);
    var sha1 = slice<global::go.crypto.tls_package.SignatureScheme>([PKCS1WithSHA1, ECDSAWithSHA1]);
    {
        var got = supportedSignatureAlgorithms(VersionTLS12); if (!slices.Equal<slice<global::go.crypto.tls_package.SignatureScheme>, global::go.crypto.tls_package.SignatureScheme>(got.slice(max(len(got) - 2, 0)), sha1)) {
            t.Errorf("got signature algorithms %v with tlssha1=1, want them to end with %v", got, sha1);
        }
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object skippingTestNotˢ = (@string)"skipping test not compatible with TLS FIPS mode"u8;

internal partial struct TestPolicyHandshake_tests /*dyn*/ {
    internal @string name;
    internal @string kex, auth;
    internal global::go.crypto.tls_package.Certificate cert;
    internal uint16 maxVersion;
    internal @string wantErr;
}

public static void TestPolicyHandshake(ж<testing.T> t) {
    var testECDSAP384Cert = newECDSAP384Cert(t);
    var tests = slice<TestPolicyHandshake_tests>([
        new("no256ecc/RSA/TLSv12", "no256ecc", "no256ecc", testRSA2048Cert, VersionTLS12, ""),
        new("no256ecc/P384/TLSv12", "no256ecc", "no256ecc", testECDSAP384Cert, VersionTLS12, ""),
        new("no256ecc/P384/TLSv13", "no256ecc", "no256ecc", testECDSAP384Cert, VersionTLS13, ""),
        // Before TLS 1.2 the server's key is checked in generateServerKeyExchange.
        new("no256ecc/P256/TLSv11", "all", "no256ecc", testECDSAP256Cert, VersionTLS11, "server: tls: certificate is not allowed"),
        new("no256ecc/P256/TLSv12", "all", "no256ecc", testECDSAP256Cert, VersionTLS12, "tlsauth=no256ecc"),
        new("no256ecc/P256/TLSv13", "all", "no256ecc", testECDSAP256Cert, VersionTLS13, "tlsauth=no256ecc"),
        new("no256ecc/Ed25519/TLSv13", "all", "no256ecc", testEd25519Cert, VersionTLS13, "tlsauth=no256ecc"),
        new("kexpq/TLSv13", "pq", "all", testECDSAP256Cert, VersionTLS13, ""),
        new("kexpq/TLSv12", "pq", "all", testECDSAP256Cert, VersionTLS12, "GODEBUG setting tlskex=pq requires TLS 1.3")
    ]);
    foreach (var (_, vᴛ1) in range(tests)) {
        ref var test = ref heap(new TestPolicyHandshake_tests(), out var Ꮡtest);
        test = vᴛ1;

        var testʗ1 = test;
        t.Run(test.name, [GoFunc("TestPolicyHandshake.func1")] (ж<testing.T> tΔ1) => {
            if (fips140tls.Required() && (testʗ1.cert.Leaf == testEd25519Cert.Leaf || testʗ1.maxVersion < VersionTLS12)) {
                tΔ1.Skip(skippingTestNotˢ);
            }
            setPolicy(tΔ1, testʗ1.kex, testʗ1.auth);
            var serverConfig = Ꮡ(new Config(Certificates: [testʗ1.cert], Time: testTime,
                MinVersion: VersionTLS10));
            var clientConfig = Ꮡ(new Config(InsecureSkipVerify: true, ServerName: "servername",
                MinVersion: VersionTLS10, MaxVersion: testʗ1.maxVersion, Time: testTime));
            var (ss, cs, err) = testHandshake(tΔ1, clientConfig, serverConfig);
            if (testʗ1.wantErr != ""u8) {
                if (err == nil || !strings.Contains(err.Error(), testʗ1.wantErr)) {
                    tΔ1.Errorf("got error %v, want it to contain %q", err, testʗ1.wantErr);
                }
                return;
            }
            if (err != nil) {
                tΔ1.Fatal(err);
            }
            if (ss.Version != testʗ1.maxVersion || cs.Version != testʗ1.maxVersion) {
                tΔ1.Errorf("got versions %#x and %#x, want %#x", ss.Version, cs.Version, testʗ1.maxVersion);
            }
            if (!kexPolicyAllowsCurve(ss.CurveID) || ss.CurveID != cs.CurveID) {
                tΔ1.Errorf("got curves %v and %v", ss.CurveID, cs.CurveID);
            }
        });
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object acceptedCertificateOnAˢ = (@string)"accepted certificate on a curve the client did not offer"u8;

public static void TestPolicyKEXCertificateCurve(ж<testing.T> t) {
    setPolicy(t, no256eccˢ, allˢ);
    // The peer offers P-256 for the certificate and P-384 for ECDHE.
    var chi = Ꮡ(new ClientHelloInfo(
        SupportedVersions: [VersionTLS12],
        SupportedCurves: [CurveP256, CurveP384],
        SupportedPoints: [pointFormatUncompressed],
        CipherSuites: [TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256],
        SignatureSchemes: [ECDSAWithP256AndSHA256]
    ));
    {
        var err = chi.SupportsCertificate(ᏑtestECDSAP256Cert); if (err != nil) {
            t.Fatalf("P-256 signing key with P-384 key exchange: %v", err);
        }
    }
    chi.SupportedCurves = [CurveP384];
    {
        var err = chi.SupportsCertificate(ᏑtestECDSAP256Cert); if (err == nil) {
            t.Error(acceptedCertificateOnAˢ);
        }
    }
}

public static void TestPolicyClientHelloSignatureAlgorithms(ж<testing.T> t) {
    setPolicy(t, allˢ, no256eccˢ);
    foreach (var (_, vᴛ1) in range(slice<uint16>([VersionTLS12, VersionTLS13]))) {
        ref var maxVersion = ref heap(new uint16(), out var ᏑmaxVersion);
        maxVersion = vᴛ1;

        var c = Client(default, Ꮡ(new Config(ServerName: "example.com", MinVersion: VersionTLS12, MaxVersion: maxVersion)));
        var (hello, _, _, err) = c.makeClientHello();
        if (err != nil) {
            t.Fatal(err);
        }
        foreach (var (_, algorithms) in range(slice<slice<global::go.crypto.tls_package.SignatureScheme>>([hello.supportedSignatureAlgorithms, hello.supportedSignatureAlgorithmsCert]))) {
            var (got, want) = (slices.Contains(algorithms, ECDSAWithP256AndSHA256), maxVersion == VersionTLS12); if (got != want) {
                t.Errorf("max %s: got %v, want ECDSA/SHA-256 present = %t", VersionName(maxVersion), algorithms, want);
            }
        }
    }
}

public static void TestPolicyCertificateSelection(ж<testing.T> t) {
    // The server skips the certificates it is not allowed to use, even if the
    // client doesn't send signature_algorithms, like before TLS 1.2.
    foreach (var (_, vᴛ1) in range(slice<uint16>([VersionTLS10, VersionTLS11, VersionTLS12, VersionTLS13]))) {
        ref var version = ref heap(new uint16(), out var Ꮡversion);
        version = vᴛ1;

        var versionʗ1 = version;
        t.Run(VersionName(version), [GoFunc("TestPolicyCertificateSelection.func1")] (ж<testing.T> tΔ1) => {
            if (fips140tls.Required() && versionʗ1 < VersionTLS12) {
                tΔ1.Skip(skippingTestNotˢ);
            }
            var testECDSAP384Cert = newECDSAP384Cert(tΔ1);
            setPolicy(tΔ1, allˢ, no256eccˢ);
            var serverConfig = Ꮡ(new Config(Certificates: [testECDSAP256Cert, testECDSAP384Cert],
                Time: testTime, MinVersion: VersionTLS10));
            var clientConfig = Ꮡ(new Config(InsecureSkipVerify: true, MinVersion: VersionTLS10,
                MaxVersion: versionʗ1, Time: testTime));
            var (_, cs, err) = testHandshake(tΔ1, clientConfig, serverConfig);
            if (err != nil) {
                tΔ1.Fatal(err);
            }
            var got = cs.PeerCertificates[0]; if (!got.Equal(testECDSAP384Cert.Leaf)) {
                tΔ1.Errorf("server selected the certificate of %v, want the P-384 one", got.Subject);
            }
        });
    }
}

internal partial struct policyCerts {
    internal ж<fipsCertificate> rootP384, rootP256;
    internal ж<fipsCertificate> p384, p256;    // leaves issued by rootP384
    internal ж<fipsCertificate> p384UnderP256; // leaf issued by rootP256
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string rp384ˢ => ref rp384ˢᵇ;
private static readonly @string rp384ˢᵇ = "RP384"u8;
internal static ref readonly @string rp256ˢ => ref rp256ˢᵇ;
private static readonly @string rp256ˢᵇ = "RP256"u8;
internal static ref readonly @string l1Rp384ˢ => ref l1Rp384ˢᵇ;
private static readonly @string l1Rp384ˢᵇ = "L1_RP384"u8;
internal static ref readonly @string l2Rp384ˢ => ref l2Rp384ˢᵇ;
private static readonly @string l2Rp384ˢᵇ = "L2_RP384"u8;
internal static ref readonly @string l3Rp256ˢ => ref l3Rp256ˢᵇ;
private static readonly @string l3Rp256ˢᵇ = "L3_RP256"u8;

internal static policyCerts newPolicyCerts(ж<testing.T> t) {
    const nint ca = /* fipsCertCA | fipsCertFIPSOK */ 128;
    const nint leaf = /* fipsCertLeaf | fipsCertFIPSOK */ 129;
    policyCerts c = default;
    c.rootP384 = fipsCert(t, rp384ˢ, fipsECDSAKey(t, elliptic.P384()).OrTypedNil(), nil, ca);
    c.rootP256 = fipsCert(t, rp256ˢ, fipsECDSAKey(t, elliptic.P256()).OrTypedNil(), nil, ca);
    c.p384 = fipsCert(t, l1Rp384ˢ, fipsECDSAKey(t, elliptic.P384()).OrTypedNil(), c.rootP384, leaf);
    c.p256 = fipsCert(t, l2Rp384ˢ, fipsECDSAKey(t, elliptic.P256()).OrTypedNil(), c.rootP384, leaf);
    c.p384UnderP256 = fipsCert(t, l3Rp256ˢ, fipsECDSAKey(t, elliptic.P384()).OrTypedNil(), c.rootP256, leaf);
    return c;
}

internal partial struct policyPeers {
    internal ж<fipsCertificate> serverCert;
    internal ж<fipsCertificate> serverRoot; // nil to not verify the server certificate
    internal ж<fipsCertificate> clientCert; // nil for no client certificate
    internal ж<fipsCertificate> clientRoot; // nil to not verify the client certificate
}

internal static (ж<global::go.crypto.tls_package.Config> clientConfig, ж<global::go.crypto.tls_package.Config> serverConfig) configs⁔(/*this*/ policyPeers p, uint16 version) {
    ж<global::go.crypto.tls_package.Config> clientConfig = default;
    ж<global::go.crypto.tls_package.Config> serverConfig = default;

    var now = [GoFunc("policyPeers.configs.func1")] () => time.Unix(0, 0);
    [GoFunc("policyPeers.configs.func2")] slice<global::go.crypto.tls_package.Certificate> certificate(ж<fipsCertificate> c) => slice<global::go.crypto.tls_package.Certificate>([new(ΔCertificate: [c.der], PrivateKey: c.key, Leaf: c.cert)]);
    [GoFunc("policyPeers.configs.func3")] ж<Δx509.CertPool> pool(ж<fipsCertificate> c) {
        var poolΔ1 = Δx509.NewCertPool();
        poolΔ1.AddCert(c.cert);
        return poolΔ1;
    }
    clientConfig = Ꮡ(new Config(ServerName: "example.com", Time: now, MaxVersion: version));
    serverConfig = Ꮡ(new Config(Time: now, Certificates: certificate(p.serverCert)));
    if (p.serverRoot != nil) {
        clientConfig.RootCAs = pool(p.serverRoot);
    } else {
        clientConfig.InsecureSkipVerify = true;
    }
    if (p.clientCert != nil) {
        clientConfig.Certificates = certificate(p.clientCert);
        serverConfig.ClientAuth = RequireAnyClientCert;
    }
    if (p.clientRoot != nil) {
        serverConfig.ClientAuth = RequireAndVerifyClientCert;
        serverConfig.ClientCAs = pool(p.clientRoot);
    }
    return (clientConfig, serverConfig);
}

// Hoisted Go string constant (single allocation; Go keeps it in RODATA)
internal static ref readonly @string chainErrᶜ => ref chainErrᶜᵇ;
private static readonly @string chainErrᶜᵇ = "certificate chain is not allowed by GODEBUG setting tlsauth=no256ecc"u8;

internal partial struct TestPolicyCertificates_tests /*dyn*/ {
    internal @string name;
    internal policyPeers peers;
    internal @string wantErr;
}

public static void TestPolicyCertificates(ж<testing.T> t) {
    var c = newPolicyCerts(t);
    @string chainErr = chainErrᶜ;
    var tests = slice<TestPolicyCertificates_tests>([
        new("Server/P384", new policyPeers(serverCert: c.p384, serverRoot: c.rootP384), ""),
        new("Server/P384UnderP256", new policyPeers(serverCert: c.p384UnderP256, serverRoot: c.rootP256), chainErr),
        new("Client/P384", new policyPeers(serverCert: c.p384, clientCert: c.p384, clientRoot: c.rootP384), ""),
        new("Client/P384UnderP256", new policyPeers(serverCert: c.p384, clientCert: c.p384UnderP256, clientRoot: c.rootP256), chainErr),
        // The client doesn't send a certificate it is not allowed to use.
        new("Client/P256", new policyPeers(serverCert: c.p384, clientCert: c.p256), "client didn't provide a certificate")
    ]);
    foreach (var (_, vᴛ1) in range(tests)) {
        ref var test = ref heap(new TestPolicyCertificates_tests(), out var Ꮡtest);
        test = vᴛ1;

        foreach (var (_, version) in range(slice<uint16>([VersionTLS12, VersionTLS13]))) {
            var evalᴛ1 = VersionName(version);
            var testʗ1 = test;
            t.Run(test.name + "/"u8 + evalᴛ1, [GoFunc("TestPolicyCertificates.func1")] (ж<testing.T> tΔ1) => {
                setPolicy(tΔ1, allˢ, no256eccˢ);
                var (clientConfig, serverConfig) = testʗ1.peers.configs(version);
                var (ss, cs, err) = policyHandshake(tΔ1, clientConfig, serverConfig);
                if (testʗ1.wantErr != ""u8) {
                    if (err == nil || !strings.Contains(err.Error(), testʗ1.wantErr)) {
                        tΔ1.Errorf("got error %v, want it to contain %q", err, testʗ1.wantErr);
                    }
                    return;
                }
                if (err != nil) {
                    tΔ1.Fatal(err);
                }
                {
                    var chains = cs.VerifiedChains; if (testʗ1.peers.serverRoot != nil && len(chains) != 1) {
                        tΔ1.Errorf("client got %d verified chains, want 1", len(chains));
                    }
                }
                {
                    var chains = ss.VerifiedChains; if (testʗ1.peers.clientRoot != nil && len(chains) != 1) {
                        tΔ1.Errorf("server got %d verified chains, want 1", len(chains));
                    }
                }
            });
        }
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string tlsCertificateIsNotˢ => ref tlsCertificateIsNotˢᵇ;
private static readonly @string tlsCertificateIsNotˢᵇ = "tls: certificate is not allowed by GODEBUG setting tlsauth=no256ecc"u8;

public static partial void TestPolicyLegacyClientCertificate(ж<testing.T> t) { GoFrame ᒐ = default; try {
    if (fips140tls.Required()) {
        t.Skip(skippingTestNotˢ);
    }
    setPolicy(t, allˢ, no256eccˢ);
    var (c, s) = localPipe(new tls_test_package.testing_TжTB(t));
    var cʗ1 = c;
    defer(() => cʗ1.Close(), ref ᒐ);
    var sʗ1 = s;
    defer(() => sʗ1.Close(), ref ᒐ);
    var serverConfig = Ꮡ(new Config(Certificates: [testRSA2048Cert], Time: testTime,
        MinVersion: VersionTLS10, ClientAuth: RequireAnyClientCert));
    var clientConfig = Ꮡ(new Config(InsecureSkipVerify: true, Time: testTime,
        MinVersion: VersionTLS10, MaxVersion: VersionTLS11,
        GetClientCertificate: [GoFunc("TestPolicyLegacyClientCertificate.func1")] (ж<global::go.crypto.tls_package.CertificateRequestInfo> _) => (ᏑtestECDSAP256Cert, default)
    ));
    var done = new channel<EmptyStruct>(0);
    var doneʗ1 = done;
    var sʗ2 = s;
    var serverConfigʗ1 = serverConfig;
    goǃ([GoFunc("TestPolicyLegacyClientCertificate.func2")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => close(ᴛ1), doneʗ1, ref ᒐ);
        Server(sʗ2, serverConfigʗ1).Handshake();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    var err = Client(c, clientConfig).Handshake();
    c.Close();
    ᐸꟷ(done); // the server reads the policy
    @string want = tlsCertificateIsNotˢ; if (err == nil || err.Error() != want) {
        t.Errorf("got error %v, want %q", err, want);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static void TestPolicyPeerLeaf(ж<testing.T> t) {
    var testECDSAP384Cert = newECDSAP384Cert(t);
    setPolicy(t, allˢ, no256eccˢ);
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestPolicyPeerLeaf.func1")] ж<global::go.crypto.tls_package.Conn> newConn(ж<testing.T> tΔ1, bool client, ж<global::go.crypto.tls_package.Config> configΔ1) {
        var (c, s) = localPipe(new tls_test_package.testing_TжTB(tΔ1));
        var cʗ1 = c;
        var sʗ1 = s;
        tΔ1.Cleanup([GoFunc("TestPolicyPeerLeaf.func1.1")] () => {
            cʗ1.Close();
            sʗ1.Close();
        });
        goǃ((ᴛ1, ᴛ2) => io.Copy(ᴛ1, ᴛ2), io.Discard, tls_test_package.net_ConnᴠReader.ᐧFrom(s)); // alerts
        var conn = Server(c, configΔ1);
        if (client) {
            conn = Client(c, configΔ1);
        }
        conn.vers = VersionTLS13;
        return conn;
    }
    [GoFunc("TestPolicyPeerLeaf.func2")] void check(@string side, error p256Err, error p384Err) {
        @string want = side + "'s certificate is not allowed by GODEBUG setting tlsauth=no256ecc"u8;
        if (p256Err == nil || !strings.Contains(p256Err.Error(), want)) {
            t.Errorf("got error %v, want %q", p256Err, want);
        }
        if (p384Err != nil) {
            t.Errorf("%s's P-384 certificate rejected: %v", side, p384Err);
        }
    }
    var config = Ꮡ(new Config(InsecureSkipVerify: true, ClientAuth: RequireAnyClientCert));
    check(serverˢ, newConn(t, true, config).verifyServerCertificate(testECDSAP256Cert.ΔCertificate),
        newConn(t, true, config).verifyServerCertificate(testECDSAP384Cert.ΔCertificate));
    check(clientˢ, newConn(t, false, config).processCertsFromClient(testECDSAP256Cert),
        newConn(t, false, config).processCertsFromClient(testECDSAP384Cert));
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object sessionNotFoundInTheˢ = (@string)"session not found in the client cache"u8;

internal partial struct TestPolicyResumption_outcome /*num:nint*/;

internal partial struct TestPolicyResumption_tests /*dyn*/ {
    internal @string name;
    internal @string kex, auth;
    internal uint16 version;
    internal policyPeers peers;
    // The session is established with P-256, and then each side is made
    // to believe it was established with these key exchanges.
    internal global::go.crypto.tls_package.CurveID client, server;
    internal TestPolicyResumption_outcome want;
}

public static void TestPolicyResumption(ж<testing.T> t) {
    setPolicy(t, allˢ, allˢ);
    TestPolicyResumption_outcome resumes = /* iota */ 0;
    TestPolicyResumption_outcome fullHandshake = 1;
    // fails means the session is declined and then the full handshake
    // fails, since a resumption would have succeeded.
    TestPolicyResumption_outcome fails = 2;
    var c = newPolicyCerts(t);
    var unverified = new policyPeers(serverCert: c.p384);
    var clientChain = new policyPeers(serverCert: c.p384, clientCert: c.p384UnderP256, clientRoot: c.rootP256);
    global::go.crypto.tls_package.CurveID p256 = /* CurveP256 */ 23;
    global::go.crypto.tls_package.CurveID p384 = /* CurveP384 */ 24;
    var tests = slice<TestPolicyResumption_tests>([
        // Both sides check the original key exchange: each row hides it from
        // the other side, which would then resume.
        new("tlskex=no256ecc/Client", "no256ecc", "all", VersionTLS12, unverified, p256, p384, fullHandshake),
        new("tlskex=no256ecc/Server", "no256ecc", "all", VersionTLS12, unverified, p384, p256, fullHandshake),
        new("tlskex=no256ecc/Allowed", "no256ecc", "all", VersionTLS12, unverified, p384, p384, resumes),
        // A zero key exchange is the RSA key exchange.
        new("tlskex=no256ecc/RSA", "no256ecc", "all", VersionTLS12, unverified, 0, 0, resumes),
        // TLS 1.3 resumption runs a new key exchange.
        new("tlskex=no256ecc", "no256ecc", "all", VersionTLS13, unverified, p256, p256, resumes),
        new("tlskex=pq", "pq", "all", VersionTLS13, unverified, p256, p256, resumes),
        // The client checks the server's certificates in loadSession.
        new("ServerLeaf", "all", "no256ecc", VersionTLS12, new policyPeers(serverCert: c.p256), p256, p256, fails),
        new("ServerChain", "all", "no256ecc", VersionTLS13, new policyPeers(serverCert: c.p384UnderP256, serverRoot: c.rootP256), p256, p256, fails),
        new("ServerAllowed", "all", "no256ecc", VersionTLS12, new policyPeers(serverCert: c.p384, serverRoot: c.rootP384), p256, p256, resumes),
        // The server checks the client's certificates in checkForResumption.
        new("ClientChain", "all", "no256ecc", VersionTLS12, clientChain, p256, p256, fails),
        new("ClientChain", "all", "no256ecc", VersionTLS13, clientChain, p256, p256, fails),
        new("ClientAllowed", "all", "no256ecc", VersionTLS13, new policyPeers(serverCert: c.p384, clientCert: c.p384, clientRoot: c.rootP384), p256, p256, resumes)
    ]);
    foreach (var (_, vᴛ1) in range(tests)) {
        ref var test = ref heap(new TestPolicyResumption_tests(), out var Ꮡtest);
        test = vᴛ1;

        var evalᴛ1 = VersionName(test.version);
        var testʗ1 = test;
        t.Run(test.name + "/"u8 + evalᴛ1, [GoFunc("TestPolicyResumption.func1")] (ж<testing.T> tΔ1) => {
            var (clientConfig, serverConfig) = testʗ1.peers.configs(testʗ1.version);
            clientConfig.ClientSessionCache = NewLRUClientSessionCache(1);
            clientConfig.CurvePreferences = [p256];
            {
                var (_, _, errΔ1) = policyHandshake(tΔ1, clientConfig, serverConfig); if (errΔ1 != nil) {
                    tΔ1.Fatalf("handshake failed: %v", errΔ1);
                }
            }
            var (state, _, err) = policyHandshake(tΔ1, clientConfig, serverConfig);
            if (err != nil || !state.DidResume || state.CurveID != p256) {
                tΔ1.Fatalf("got DidResume = %v with %v, %v, want resumption with P-256", state.DidResume, state.CurveID, err);
            }

            var (session, ok) = clientConfig.ClientSessionCache.Get(exampleComˢ);
            if (!ok) {
                tΔ1.Fatal(sessionNotFoundInTheˢ);
            }
            session.session.curveID = testʗ1.client;
            var serverConfigʗ1 = serverConfig;
            var testʗ2 = testʗ1;
            serverConfig.UnwrapSession = [GoFunc("TestPolicyResumption.func1.1")] (slice<byte> identity, global::go.crypto.tls_package.ConnectionState cs) => {
                var (sessionΔ1, errΔ1) = serverConfigʗ1.DecryptTicket(identity, cs);
                if (sessionΔ1 != nil) {
                    sessionΔ1.curveID = testʗ2.server;
                }
                return (sessionΔ1, errΔ1);
            };

            clientConfig.CurvePreferences = default;
            setPolicy(tΔ1, testʗ1.kex, testʗ1.auth);
            (state, _, err) = policyHandshake(tΔ1, clientConfig, serverConfig);
            if (testʗ1.want == fails) {
                if (err == nil) {
                    tΔ1.Errorf("handshake succeeded (resumed: %v), want error", state.DidResume);
                }
                return;
            }
            if (err != nil) {
                tΔ1.Fatalf("handshake failed: %v", err);
            }
            if (state.DidResume != (testʗ1.want == resumes)) {
                tΔ1.Errorf("DidResume = %v", state.DidResume);
            }
            if (state.CurveID != 0 && !kexPolicyAllowsCurve(state.CurveID)) {
                tΔ1.Errorf("connection used disallowed key exchange %v", state.CurveID);
            }
        });
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string iRaˢ => ref iRaˢᵇ;
private static readonly @string iRaˢᵇ = "I_RA"u8;
internal static ref readonly @string iRbˢ => ref iRbˢᵇ;
private static readonly @string iRbˢᵇ = "I_RB"u8;
internal static ref readonly @string rebuiltChainˢ => ref rebuiltChainˢᵇ;
private static readonly @string rebuiltChainˢᵇ = "RebuiltChain"u8;
internal static readonly object acceptedACachedChainˢ = (@string)"accepted a cached chain whose trust anchor was replaced"u8;
internal static readonly object sessionNotFoundInClientˢ = (@string)"session not found in client cache"u8;
internal static ref readonly @string certificateChainIsNotˢ => ref certificateChainIsNotˢᵇ;
private static readonly @string certificateChainIsNotˢᵇ = "certificate chain is not allowed by GODEBUG setting tlsauth=no256ecc"u8;

public static void TestPolicyResumptionChains(ж<testing.T> t) {
    const nint ca = /* fipsCertCA | fipsCertFIPSOK */ 128;
    const nint leaf = /* fipsCertLeaf | fipsCertFIPSOK */ 129;
    // The leaf chains to both a P-384 and a P-256 root, through two
    // certificates of the same intermediate.
    var rootP384 = fipsCert(t, "RA", fipsECDSAKey(t, elliptic.P384()).OrTypedNil(), nil, ca);
    var rootP256 = fipsCert(t, "RB", fipsECDSAKey(t, elliptic.P256()).OrTypedNil(), nil, ca);
    var intermediateKey = fipsECDSAKey(t, elliptic.P384());
    var intermediateA = fipsCert(t, iRaˢ, intermediateKey.OrTypedNil(), rootP384, ca);
    var intermediateB = fipsCert(t, iRbˢ, intermediateKey.OrTypedNil(), rootP256, ca);
    var l = fipsCert(t, "L_I", fipsECDSAKey(t, elliptic.P384()).OrTypedNil(), intermediateA, leaf);
    ref var cert = ref heap<global::go.crypto.tls_package.Certificate>(new Certificate(ΔCertificate: [l.der, intermediateA.der, intermediateB.der], PrivateKey: l.key), out var Ꮡcert);
    var roots = Δx509.NewCertPool();
    roots.AddCert(rootP384.cert);
    roots.AddCert(rootP256.cert);
    var now = [GoFunc("TestPolicyResumptionChains.func1")] () => time.Unix(0, 0);

    var intermediateBʗ1 = intermediateB;
    var lʗ1 = l;
    var nowʗ1 = now;
    var rootP256ʗ1 = rootP256;
    t.Run(rebuiltChainˢ, [GoFunc("TestPolicyResumptionChains.func2")] (ж<testing.T> tΔ1) => {
        setPolicy(tΔ1, allˢ, no256eccˢ);
        // The intermediate used to be a trust anchor. Verify can still
        // build a chain from it, but only through the disallowed P-256 root.
        var trusted = Δx509.NewCertPool();
        trusted.AddCert(rootP256ʗ1.cert);
        var cached = slice<slice<ж<Δx509.Certificate>>>([[lʗ1.cert, intermediateBʗ1.cert]]);
        if (anyValidVerifiedChain(cached, new Δx509.VerifyOptions(Roots: trusted, CurrentTime: nowʗ1()))) {
            tΔ1.Error(acceptedACachedChainˢ);
        }
    });

    foreach (var (_, vᴛ1) in range(slice<uint16>([VersionTLS12, VersionTLS13]))) {
        ref var version = ref heap(new uint16(), out var Ꮡversion);
        version = vᴛ1;

        var certʗ1 = cert;
        var nowʗ2 = now;
        var rootP256ʗ2 = rootP256;
        var rootsʗ1 = roots;
        var versionʗ1 = version;
        t.Run(VersionName(version), [GoFunc("TestPolicyResumptionChains.func3")] (ж<testing.T> tΔ2) => {
            // Both peers authenticate with cert.
            var evalᴛ1 = NewLRUClientSessionCache(1);
            var clientConfig = Ꮡ(new Config(ServerName: "example.com", Time: nowʗ2, MaxVersion: versionʗ1,
                RootCAs: rootsʗ1, Certificates: [certʗ1],
                ClientSessionCache: evalᴛ1));
            var serverConfig = Ꮡ(new Config(Time: nowʗ2, Certificates: [certʗ1],
                ClientAuth: RequireAndVerifyClientCert, ClientCAs: rootsʗ1));

            var clientConfigʗ1 = clientConfig;
            var serverConfigʗ1 = serverConfig;
            [GoFunc("TestPolicyResumptionChains.func3.1")] void handshake(bool wantResume, nint wantChains) {
                tΔ2.Helper();
                var (ss, cs, err) = testHandshake(tΔ2, clientConfigʗ1, serverConfigʗ1);
                if (err != nil) {
                    tΔ2.Fatalf("handshake failed: %v", err);
                }
                if (ss.DidResume != wantResume) {
                    tΔ2.Errorf("DidResume = %v, want %v", ss.DidResume, wantResume);
                }
                foreach (var (side, chains) in new map<@string, slice<slice<ж<Δx509.Certificate>>>>{["client"] = cs.VerifiedChains, ["server"] = ss.VerifiedChains}) {
                    if (len(chains) != wantChains) {
                        tΔ2.Errorf("%s got %d verified chains, want %d", side, len(chains), wantChains);
                    }
                    foreach (var (_, chain) in range(chains)) {
                        foreach (var (_, c) in range(chain)) {
                            if (!authPolicyAllowsPublicKey(c.PublicKey)) {
                                tΔ2.Errorf("%s got a verified chain with disallowed certificate %v", side, c.Subject);
                            }
                        }
                    }
                }
            }
            handshake(false, 2);
            handshake(true, 2);
            var (session, ok) = clientConfig.ClientSessionCache.Get(exampleComˢ);
            if (!ok) {
                tΔ2.Fatal(sessionNotFoundInClientˢ);
            }
            setPolicy(tΔ2, allˢ, no256eccˢ);
            handshake(true, 1);

            // Retry the original ticket with only the P-256 root trusted on one
            // side. Neither cached chain is both trusted and allowed by tlsauth.
            var p256Only = Δx509.NewCertPool();
            p256Only.AddCert(rootP256ʗ2.cert);
            foreach (var (_, side) in range(slice<@string>(["Client", "Server"]))) {
                var clientConfigʗ2 = clientConfig;
                var p256Onlyʗ1 = p256Only;
                var serverConfigʗ2 = serverConfig;
                var sessionʗ1 = session;
                tΔ2.Run(side, [GoFunc("TestPolicyResumptionChains.func3.2")] (ж<testing.T> tΔ3) => {
                    var (cli, srv) = (clientConfigʗ2.Clone(), serverConfigʗ2.Clone());
                    cli.ClientSessionCache = NewLRUClientSessionCache(1);
                    cli.ClientSessionCache.Put(exampleComˢ, sessionʗ1);
                    if (side == "Client"u8) {
                        cli.RootCAs = p256Onlyʗ1;
                    } else {
                        srv.ClientCAs = p256Onlyʗ1;
                    }
                    var (_, _, err) = policyHandshake(tΔ3, cli, srv);
                    if (err == nil || !strings.Contains(err.Error(), certificateChainIsNotˢ)) {
                        tΔ3.Errorf("got %v, want full handshake rejecting the P-256 chain", err);
                    }
                });
            }
        });
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string exampleGoDevˢ => ref exampleGoDevˢᵇ;
private static readonly @string exampleGoDevˢᵇ = "example.go.dev"u8;
internal static ref readonly @string clientUnrecordedˢ => ref clientUnrecordedˢᵇ;
private static readonly @string clientUnrecordedˢᵇ = "client/unrecorded"u8;

public static void TestPolicyEarlyData(ж<testing.T> t) {
    setPolicy(t, allˢ, allˢ);
    // run establishes a session with the given key exchange and early data
    // enabled, like TestQUICEarlyData, then resumes it with tlskex=no256ecc.
    // If unrecorded is set, the client's session loses its key exchange,
    // like one that went through SessionState.Bytes.
    [GoFunc("TestPolicyEarlyData.func1")] void run(ж<testing.T> tΔ1, global::go.crypto.tls_package.CurveID curve, bool unrecorded) {
        var clientConfig = Ꮡ(new QUICConfig(TLSConfig: testConfig.Clone()));
        clientConfig.TLSConfig.MinVersion = VersionTLS13;
        var evalᴛ1 = NewLRUClientSessionCache(1);
        clientConfig.TLSConfig.ClientSessionCache = evalᴛ1;
        clientConfig.TLSConfig.ServerName = exampleGoDevˢ;
        clientConfig.TLSConfig.NextProtos = ["h3"];
        clientConfig.TLSConfig.CurvePreferences = [curve];
        var serverConfig = Ꮡ(new QUICConfig(TLSConfig: testConfig.Clone()));
        serverConfig.TLSConfig.MinVersion = VersionTLS13;
        serverConfig.TLSConfig.NextProtos = ["h3"];
        serverConfig.TLSConfig.CurvePreferences = default;

        var cli = newTestQUICClient(tΔ1, clientConfig);
        cli.conn.SetTransportParameters(default);
        var srv = newTestQUICServer(tΔ1, serverConfig);
        srv.conn.SetTransportParameters(default);
        srv.ticketOpts.EarlyData = true;
        {
            var err = runTestQUICConnection(context.Background(), cli, srv, default); if (err != nil) {
                tΔ1.Fatalf("error during first connection handshake: %v", err);
            }
        }
        {
            var got = cli.conn.ConnectionState().CurveID; if (got != curve) {
                tΔ1.Fatalf("first connection used %v, want %v", got, curve);
            }
        }
        if (unrecorded) {
            var (session, ok) = clientConfig.TLSConfig.ClientSessionCache.Get(clientConfig.TLSConfig.ServerName);
            if (!ok) {
                tΔ1.Fatal(sessionNotFoundInTheˢ);
            }
            session.session.curveID = 0;
        }

        clientConfig.TLSConfig.CurvePreferences = [CurveP384];
        setPolicy(tΔ1, no256eccˢ, allˢ);
        cli = newTestQUICClient(tΔ1, clientConfig);
        cli.conn.SetTransportParameters(default);
        srv = newTestQUICServer(tΔ1, serverConfig);
        srv.conn.SetTransportParameters(default);
        {
            var err = runTestQUICConnection(context.Background(), cli, srv, default); if (err != nil) {
                tΔ1.Fatalf("error during second connection handshake: %v", err);
            }
        }
        if (!cli.conn.ConnectionState().DidResume) {
            tΔ1.Errorf("second connection did not use session resumption");
        }
        {
            var got = cli.conn.ConnectionState().CurveID; if (got != CurveP384) {
                tΔ1.Fatalf("second connection used %v, want %v", got, CurveP384);
            }
        }
        var cliSecret = cli.writeSecret[QUICEncryptionLevelEarly];
        if (cliSecret.secret == nil) {
            tΔ1.Errorf("client did not receive early data write secret");
        }
        var srvSecret = srv.readSecret[QUICEncryptionLevelEarly];
        if (srvSecret.secret == nil) {
            tΔ1.Errorf("server did not receive early data read secret");
        }
        if (cliSecret.suite != srvSecret.suite || !bytes.Equal(cliSecret.secret, srvSecret.secret)) {
            tΔ1.Errorf("client early data secret does not match server");
        }
        if (cli.earlyDataRejected) {
            tΔ1.Errorf("client received QUICEarlyDataRejected");
        }
    }

    // Early data is accepted regardless of whether the original key exchange
    // is allowed or known, while the fresh key exchange must satisfy tlskex.
    var runʗ1 = run;
    t.Run(serverˢ, [GoFunc("TestPolicyEarlyData.func2")] (ж<testing.T> tΔ2) => {
        runʗ1(tΔ2, X25519MLKEM768, false);
    });
    var runʗ2 = run;
    t.Run(clientˢ, [GoFunc("TestPolicyEarlyData.func3")] (ж<testing.T> tΔ3) => {
        runʗ2(tΔ3, CurveP256, false);
    });
    var runʗ3 = run;
    t.Run(clientUnrecordedˢ, [GoFunc("TestPolicyEarlyData.func4")] (ж<testing.T> tΔ4) => {
        runʗ3(tΔ4, X25519MLKEM768, true);
    });
}

internal static global::go.crypto.tls_package.EncryptedClientHelloKey testECHKey(ж<testing.T> t, uint8 id, hpke.KEM kem) {
    t.Helper();
    var (priv, err) = kem.GenerateKey();
    if (err != nil) {
        t.Fatal(err);
    }
    (var privBytes, err) = priv.Bytes();
    if (err != nil) {
        t.Fatal(err);
    }
    ref var b = ref heap(new cryptobyte.Builder(), out var Ꮡb);
    b.AddUint16(extensionEncryptedClientHello);
    var privʗ1 = priv;
    Ꮡb.AddUint16LengthPrefixed([GoFunc("testECHKey.func1")] (ж<cryptobyte.Builder> bΔ1) => {
        bΔ1.AddUint8(id);
        bΔ1.AddUint16(kem.ID());
        var privʗ2 = privʗ1;
        bΔ1.AddUint16LengthPrefixed([GoFunc("testECHKey.func1.1")] (ж<cryptobyte.Builder> bΔ2) => {
            bΔ2.AddBytes(privʗ2.PublicKey().Bytes());
        });
        bΔ1.AddUint16LengthPrefixed([GoFunc("testECHKey.func1.2")] (ж<cryptobyte.Builder> bΔ3) => {
            bΔ3.AddUint16(0x0001); // HKDF-SHA256
            bΔ3.AddUint16(0x0001); // AES-128-GCM
        });
        bΔ1.AddUint8(32);
        bΔ1.AddUint8LengthPrefixed([GoFunc("testECHKey.func1.3")] (ж<cryptobyte.Builder> bΔ4) => {
            bΔ4.AddBytes(slice<byte>("public.example"u8));
        });
        bΔ1.AddUint16(0); // extensions
    });
    return new EncryptedClientHelloKey(Config: b.BytesOrPanic(), PrivateKey: privBytes, SendAsRetry: true);
}

internal static slice<byte> testECHConfigList(params variadic<global::go.crypto.tls_package.EncryptedClientHelloKey> keysʗp) {
    var keys = keysʗp.slice();

    ref var b = ref heap(new cryptobyte.Builder(), out var Ꮡb);
    var keysʗ1 = keys;
    Ꮡb.AddUint16LengthPrefixed([GoFunc("testECHConfigList.func1")] (ж<cryptobyte.Builder> bΔ1) => {
        foreach (var (_, k) in range(keysʗ1)) {
            bΔ1.AddBytes(k.Config);
        }
    });
    return b.BytesOrPanic();
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string testGolangExampleˢ => ref testGolangExampleˢᵇ;
private static readonly @string testGolangExampleˢᵇ = "test.golang.example"u8;

internal static (ж<global::go.crypto.tls_package.Config> clientConfig, ж<global::go.crypto.tls_package.Config> serverConfig) testECHConfigs(params variadic<global::go.crypto.tls_package.EncryptedClientHelloKey> keysʗp) {
    ж<global::go.crypto.tls_package.Config> clientConfig = default;
    ж<global::go.crypto.tls_package.Config> serverConfig = default;
    var keys = keysʗp.slice();

    (clientConfig, serverConfig) = (testConfig.Clone(), testConfig.Clone());
    (clientConfig.CurvePreferences, serverConfig.CurvePreferences) = (default, default);
    clientConfig.MinVersion = VersionTLS13;
    clientConfig.ServerName = testGolangExampleˢ;
    clientConfig.EncryptedClientHelloConfigList = testECHConfigList(keys.ꓸꓸꓸ);
    serverConfig.EncryptedClientHelloKeys = keys;
    return (clientConfig, serverConfig);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string noValidConfigsˢ => ref noValidConfigsˢᵇ;
private static readonly @string noValidConfigsˢᵇ = "no valid configs"u8;
internal static ref readonly @string retryInvalidˢ => ref retryInvalidˢᵇ;
private static readonly @string retryInvalidˢᵇ = "retry/invalid"u8;
internal static readonly object failedToParseClientHelloˢ = (@string)"failed to parse ClientHello"u8;
internal static readonly object serverAcceptedEchWithAˢ = (@string)"server accepted ECH with a disallowed KEM"u8;

internal partial struct TestPolicyECH_tests /*dyn*/ {
    internal @string name;
    internal @string kex;
    internal TestPolicyECH_keys keys;
    // allowed are the keys allowed by the policy, which are sent as retry
    // configs. If there are none, the client can't use ECH.
    internal TestPolicyECH_keys allowed;
}

public static void TestPolicyECH(ж<testing.T> t) {
    if (fips140tls.Required()) {
        t.Skip(skippingTestNotˢ);
    }
    ref var x25519 = ref heap<global::go.crypto.tls_package.EncryptedClientHelloKey>(testECHKey(t, 1, hpke.DHKEM(ecdh.X25519())), out var Ꮡx25519);
    var p256 = testECHKey(t, 2, hpke.DHKEM(ecdh.P256()));
    var p384 = testECHKey(t, 3, hpke.DHKEM(ecdh.P384()));
    var p521 = testECHKey(t, 4, hpke.DHKEM(ecdh.P521()));
    ref var mlkem768 = ref heap<global::go.crypto.tls_package.EncryptedClientHelloKey>(testECHKey(t, 5, hpke.MLKEM768()), out var Ꮡmlkem768);
    var mlkem1024 = testECHKey(t, 6, hpke.MLKEM1024());
    var mlkem768X25519 = testECHKey(t, 7, hpke.MLKEM768X25519());
    var mlkem768P256 = testECHKey(t, 8, hpke.MLKEM768P256());
    var mlkem1024P384 = testECHKey(t, 9, hpke.MLKEM1024P384());
    var all = slice<global::go.crypto.tls_package.EncryptedClientHelloKey>([x25519, p256, p384, p521, mlkem768, mlkem1024,
        mlkem768X25519, mlkem768P256, mlkem1024P384]);
    var classical = slice<global::go.crypto.tls_package.EncryptedClientHelloKey>([x25519, p256, p384, p521]);

    var tests = slice<TestPolicyECH_tests>([
        new("all", "all", all, all),
        new("no256ecc", "no256ecc", all, [p384, p521, mlkem768, mlkem1024, mlkem768X25519, mlkem768P256, mlkem1024P384]),
        new("pq", "pq", all, [mlkem768, mlkem1024, mlkem768X25519, mlkem768P256, mlkem1024P384]),
        new("pq/Classical", "pq", classical, default)
    ]);
    foreach (var (_, vᴛ1) in range(tests)) {
        ref var test = ref heap(new TestPolicyECH_tests(), out var Ꮡtest);
        test = vᴛ1;

        var testʗ1 = test;
        t.Run(test.name, [GoFunc("TestPolicyECH.func1")] (ж<testing.T> tΔ1) => {
            setPolicy(tΔ1, testʗ1.kex, allˢ);

            slice<byte> wantRetry = default;
            if (testʗ1.allowed != nil) {
                wantRetry = testECHConfigList(testʗ1.allowed.ꓸꓸꓸ);
            }
            var (retry, errΔ1) = buildRetryConfigList(testʗ1.keys); if (errΔ1 != nil || !bytes.Equal(retry, wantRetry)) {
                tΔ1.Errorf("got retry configs %x, %v, want %x", retry, errΔ1, wantRetry);
            }

            // The server skips disallowed keys, so if ECH is accepted the
            // client picked an allowed config.
            var (clientConfig, serverConfig) = testECHConfigs(testʗ1.keys.ꓸꓸꓸ);
            var (ss, cs, err) = testHandshake(tΔ1, clientConfig, serverConfig);
            if (testʗ1.allowed == nil) {
                if (err == nil || !strings.Contains(err.Error(), noValidConfigsˢ)) {
                    tΔ1.Errorf("got error %v, want no valid configs", err);
                }
                return;
            }
            if (err != nil) {
                tΔ1.Fatal(err);
            }
            if (!ss.ECHAccepted || !cs.ECHAccepted) {
                tΔ1.Errorf("ECH not accepted: server %v, client %v", ss.ECHAccepted, cs.ECHAccepted);
            }
        });
    }

    // A config that can't be parsed is sent as a retry config without the
    // policy, as before, but not with it, as its KEM is unknown.
    var mlkem768ʗ1 = mlkem768;
    t.Run(retryInvalidˢ, [GoFunc("TestPolicyECH.func2")] (ж<testing.T> tΔ2) => {
        var invalid = new EncryptedClientHelloKey(Config: [1, 2, 3], SendAsRetry: true);
        foreach (var (kex, want) in new map<@string, slice<byte>>{
            ["all"] = testECHConfigList(invalid, mlkem768ʗ1),
            ["pq"] = testECHConfigList(mlkem768ʗ1)
        }) {
            setPolicy(tΔ2, kex, allˢ);
            var (got, err) = buildRetryConfigList([invalid, mlkem768ʗ1]); if (err != nil || !bytes.Equal(got, want)) {
                tΔ2.Errorf("tlskex=%s: got retry configs %x, %v, want %x", kex, got, err, want);
            }
        }
    });

    // A server must not decrypt a ClientHello encrypted to a disallowed key.
    // A client with the same policy never sends one, so capture one without
    // the policy and process it with it.
    var x25519ʗ1 = x25519;
    t.Run(serverˢ, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestPolicyECH.func3")] (ж<testing.T> tΔ3) => { GoFrame ᒐ = default; try {
        setPolicy(tΔ3, allˢ, allˢ);
        var (clientConfig, serverConfig) = testECHConfigs(x25519ʗ1);
        var (c, s) = localPipe(new tls_test_package.testing_TжTB(tΔ3));
        var cʗ1 = c;
        defer(() => cʗ1.Close(), ref ᒐ);
        var sʗ1 = s;
        defer(() => sʗ1.Close(), ref ᒐ);
        var done = new channel<EmptyStruct>(0);
        var cʗ2 = c;
        var clientConfigʗ1 = clientConfig;
        var doneʗ1 = done;
        goǃ([GoFunc("TestPolicyECH.func3.1")] () => { GoFrame ᒐ = default; try {
            defer(ᴛ1 => close(ᴛ1), doneʗ1, ref ᒐ);
            Client(cʗ2, clientConfigʗ1).Handshake();
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        var header = new slice<byte>(recordHeaderLen);
        var (_, errΔ1) = io.ReadFull(tls_test_package.net_ConnᴠReader.ᐧFrom(s), header); if (errΔ1 != nil) {
            tΔ3.Fatal(errΔ1);
        }
        var record = new slice<byte>(((nint)header[3] << 8 | (nint)header[4]));
        var (_, errΔ2) = io.ReadFull(tls_test_package.net_ConnᴠReader.ᐧFrom(s), record); if (errΔ2 != nil) {
            tΔ3.Fatal(errΔ2);
        }
        c.Close();
        ᐸꟷ(done); // the client reads the policy
        var outer = @new<global::go.crypto.tls_package.clientHelloMsg>();
        if (!outer.unmarshal(record)) {
            tΔ3.Fatal(failedToParseClientHelloˢ);
        }

        var server = Server(default, serverConfig);
        var (hello, ech, err) = server.processECHClientHello(outer, [x25519ʗ1]);
        if (err != nil || hello == outer || ech == nil || !server.echAccepted) {
            tΔ3.Fatalf("ECH not accepted without policy: %v", err);
        }

        setPolicy(tΔ3, no256eccˢ, allˢ);
        server = Server(default, serverConfig);
        (hello, ech, err) = server.processECHClientHello(outer, [x25519ʗ1]);
        if (err != nil) {
            tΔ3.Fatal(err);
        }
        if (hello != outer || ech != nil || server.echAccepted) {
            tΔ3.Error(serverAcceptedEchWithAˢ);
        }
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string goTlsPolicyTestˢ => ref goTlsPolicyTestˢᵇ;
private static readonly @string goTlsPolicyTestˢᵇ = "GO_TLS_POLICY_TEST"u8;
internal static ref readonly @string testRunTestPolicyGODEBUGˢ => ref testRunTestPolicyGODEBUGˢᵇ;
private static readonly @string testRunTestPolicyGODEBUGˢᵇ = "-test.run=^TestPolicyGODEBUG$"u8;
internal static ref readonly @string panicˢ => ref panicˢᵇ;
private static readonly @string panicˢᵇ = "panic: "u8;

internal partial struct TestPolicyGODEBUG_type /*dyn*/ {
    internal @string godebug, want;
}

public static void TestPolicyGODEBUG(ж<testing.T> t) {
    if (os.Getenv(goTlsPolicyTestˢ) == "1"u8) {
        fmt.Printf("tlskex=%s,tlsauth=%s\n"u8, kexPolicy, authPolicy);
        return;
    }
    foreach (var (_, vᴛ1) in range(slice<TestPolicyGODEBUG_type>([
        new("", "tlskex=all,tlsauth=all"),
        new("tlskex=,tlsauth=", "tlskex=all,tlsauth=all"),
        new("tlskex=all", "tlskex=all,tlsauth=all"),
        new("tlskex=pq,tlsauth=no256ecc", "tlskex=pq,tlsauth=no256ecc"),
        new("tlsauth=pq", "panic: crypto/tls: GODEBUG setting tlsauth=pq requires ML-DSA"),
        new("tlskex=bogus", "panic: crypto/tls: unknown GODEBUG setting tlskex=bogus"),
        new("tlsauth=1", "panic: crypto/tls: unknown GODEBUG setting tlsauth=1")
    ]))) {
        ref var test = ref heap(new TestPolicyGODEBUG_type(), out var Ꮡtest);
        test = vᴛ1;

        var testʗ1 = test;
        t.Run(test.godebug, [GoFunc("TestPolicyGODEBUG.func1")] (ж<testing.T> tΔ1) => {
            var cmd = testenv.Command(new tls_test_package.testing_TжTB(tΔ1), testenv.Executable(new tls_test_package.testing_TжTB(tΔ1)), testRunTestPolicyGODEBUGˢ);
            cmd.Env = append(cmd.Environ(), "GODEBUG="u8 + testʗ1.godebug, (@string)"GO_TLS_POLICY_TEST=1");
            var (@out, err) = cmd.CombinedOutput();
            if (!strings.Contains((@string)@out, testʗ1.want)) {
                tΔ1.Errorf("got output %q, want it to contain %q", @out, testʗ1.want);
            }
            var panics = strings.HasPrefix(testʗ1.want, panicˢ); if (panics != (err != nil)) {
                tΔ1.Errorf("got error %v", err);
            }
        });
    }
}

} // end tls_internal_test_package
