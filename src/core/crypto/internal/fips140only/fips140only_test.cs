// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.crypto.@internal;

using crypto = crypto_package;
using aes = go.crypto.aes_package;
using cipher = go.crypto.cipher_package;
using des = go.crypto.des_package;
using dsa = go.crypto.dsa_package;
using ecdh = go.crypto.ecdh_package;
using ecdsa = go.crypto.ecdsa_package;
using ed25519 = go.crypto.ed25519_package;
using elliptic = go.crypto.elliptic_package;
using hkdf = go.crypto.hkdf_package;
using hmac = go.crypto.hmac_package;
using hpke = go.crypto.hpke_package;
using cryptotest = go.crypto.@internal.cryptotest_package;
using Δfips140 = go.crypto.@internal.fips140_package;
using fips140only = go.crypto.@internal.fips140only_package;
using md5 = go.crypto.md5_package;
using mlkem = go.crypto.mlkem_package;
using mlkemtest = go.crypto.mlkem.mlkemtest_package;
using pbkdf2 = go.crypto.pbkdf2_package;
using rand = go.crypto.rand_package;
using rc4 = go.crypto.rc4_package;
using rsa = go.crypto.rsa_package;
using sha1 = go.crypto.sha1_package;
using sha256 = go.crypto.sha256_package;
// import _ "crypto/sha3" (init forced in ImportInitializers)
// import _ "crypto/sha512" (init forced in ImportInitializers)
using x509 = go.crypto.x509_package;
using pem = encoding.pem_package;
using fmt = fmt_package;
using godebug = go.@internal.godebug_package;
using testenv = go.@internal.testenv_package;
using io = io_package;
using big = math.big_package;
using os = os_package;
using strings = strings_package;
using testing = testing_package;
using chacha20poly1305 = vendor.golang.org.x.crypto.chacha20poly1305_package;
using MethodImplAttribute = global::System.Runtime.CompilerServices.MethodImplAttribute;
using MethodImplOptions = global::System.Runtime.CompilerServices.MethodImplOptions;
using encoding;
using exec = go.os.exec_package;
using go.@internal;
using go.crypto;
using go.crypto.@internal;
using go.crypto.mlkem;
using go.os;
using hash = hash_package;
using math;
using vendor.golang.org.x.crypto;

partial class fips140only_test_package {

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static ref readonly @string testRunTestFIPS140Onlyˢ => ref testRunTestFIPS140Onlyˢᵇ;
private static readonly @string testRunTestFIPS140Onlyˢᵇ = "-test.run=^TestFIPS140Only$"u8;
private static ref readonly @string testVˢ => ref testVˢᵇ;
private static readonly @string testVˢᵇ = "-test.v"u8;
private static ref readonly @string cryptocustomrand0ˢ => ref cryptocustomrand0ˢᵇ;
private static readonly @string cryptocustomrand0ˢᵇ = "cryptocustomrand=0"u8;
private static ref readonly @string godebugˢ => ref godebugˢᵇ;
private static readonly @string godebugˢᵇ = "GODEBUG"u8;
private static ref readonly @string cryptocustomrand1ˢ => ref cryptocustomrand1ˢᵇ;
private static readonly @string cryptocustomrand1ˢᵇ = "cryptocustomrand=1"u8;

public static void TestFIPS140Only(ж<testing.T> t) {
    cryptotest.MustSupportFIPS140(t);
    if (!fips140only.Enforced()) {
        var cmd = testenv.Command(new testing_TжTB(t), testenv.Executable(new testing_TжTB(t)), testRunTestFIPS140Onlyˢ, testVˢ);
        cmd.Env = append(cmd.Environ(), (@string)"GODEBUG=fips140=only");
        var (@out, err) = cmd.CombinedOutput();
        t.Logf("running with GODEBUG=fips140=only:\n%s", @out);
        if (err != nil) {
            t.Errorf("fips140=only subprocess failed: %v", err);
        }
        return;
    }
    t.Run(cryptocustomrand0ˢ, [GoFunc("TestFIPS140Only.func1")] (ж<testing.T> tΔ1) => {
        tΔ1.Setenv(godebugˢ, os.Getenv(godebugˢ) + ",cryptocustomrand=0"u8);
        testFIPS140Only(tΔ1);
    });
    t.Run(cryptocustomrand1ˢ, [GoFunc("TestFIPS140Only.func2")] (ж<testing.T> tΔ2) => {
        tΔ2.Setenv(godebugˢ, os.Getenv(godebugˢ) + ",cryptocustomrand=1"u8);
        testFIPS140Only(tΔ2);
    });
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object fips140OnlyModeNotˢ = (@string)"FIPS 140-only mode not enforced"u8;
private static ref readonly @string passwordˢ => ref passwordˢᵇ;
private static readonly @string passwordˢᵇ = "password"u8;
private static ref readonly @string beginRsaTestingKeyˢ => ref beginRsaTestingKeyˢᵇ;
private static readonly @string beginRsaTestingKeyˢᵇ = """
-----BEGIN RSA TESTING KEY-----
MIICXQIBAAKBgQDMrln6XoAa3Rjts+kRi5obbP86qSf/562RcuDO+yMXeTLHfi4M
8ubyhoFY+UKBCGBLmmTO7ikbvQgdipkT3xVkU8nM3XTW4sxrnw0X5QXsl4PGlMo0
5UufxYyQxe7bbjuwFz2XnN6Jz4orpOfO0s36/KVHj9lZRl+REpr/Jy+nJQIDAQAB
AoGAJ9WEwGO01cWSzOwXH2mGX/EKCQ4TsUuS7XwogU/B6BcXyVhmuPFq/ecsdDbq
ePc62mvdU6JpELNsyWcIXKQtYsRgJHxNS+KJkCQIq6YeiAWRG0XL6q+qVj+HtT8a
1Qrmul9ZBd23Y9wLF8pg/xWDQYvb8DPAb/xJ0e/KEBZcWU8CQQDXFCFCGpCfwyxY
Cq8G/3B94D9UYwk5mK6jRIH5m8LbaX9bKKetf8+If8TWVgeuiRjjN4WEQ78lPoSg
3Fsz2qs3AkEA85/JCudNUf2FnY+T6h1c/2SWekZiZ1NS4lCh/C7iYuAN3oa8zGkf
gjjR5e0+Z8rUAcZkTukxyLLaNqy6rs9GgwJAVR6pXvEGhcQHe7yWso1LpvWl+q7L
StkrXIBTdEb54j4pYhl/6wFnUB1I+I7JsYCeseYaWFM7hfDtKoCrM6V6FwJBANxh
KmfmnJcSkw/YlaEuNrYAs+6gRNvbEBsRfba2Yqu2qlUl5Ruz7IDMDXPEjLMvU2DX
ql2HrTU0NRlIXwdLESkCQQDGJ54H6WK1eE1YvtxCaLm28zmogcFlvc21pym+PpM1
bXVL8iKLrG91IYQByUHZIn3WVAd2bfi4MfKagRt0ggd4
-----END RSA TESTING KEY-----
"""u8.Raw();
private static readonly object fips1403ModuleV100Doesˢ = (@string)"FIPS 140-3 Module v1.0.0 does not provide HPKE GCM modes"u8;

internal static void testFIPS140Only(ж<testing.T> t) {
    if (!fips140only.Enforced()) {
        t.Fatal(fips140OnlyModeNotˢ);
    }
    t.Logf("GODEBUG=fips140=only enabled");
    Δfips140.ResetServiceIndicator();

    var (aesBlock, err) = aes.NewCipher(new slice<byte>(16));
    if (err != nil) {
        t.Fatal(err);
    }
    ref var notAESBlock = ref heap<blockWrap>(new blockWrap(aesBlock), out var ᏑnotAESBlock);
    var iv = new slice<byte>(aes.BlockSize);

    cipher.NewCBCEncrypter(aesBlock, iv);
    var ivʗ1 = iv;
    var notAESBlockʗ1 = notAESBlock;
    expectPanic(t, [GoFunc("testFIPS140Only.func1")] () => {
        cipher.NewCBCEncrypter(notAESBlockʗ1, ivʗ1);
    });
    cipher.NewCBCDecrypter(aesBlock, iv);
    var ivʗ2 = iv;
    var notAESBlockʗ2 = notAESBlock;
    expectPanic(t, [GoFunc("testFIPS140Only.func2")] () => {
        cipher.NewCBCDecrypter(notAESBlockʗ2, ivʗ2);
    });

    var aesBlockʗ1 = aesBlock;
    var ivʗ3 = iv;
    expectPanic(t, [GoFunc("testFIPS140Only.func3")] () => {
        cipher.NewCFBEncrypter(aesBlockʗ1, ivʗ3);
    });
    var aesBlockʗ2 = aesBlock;
    var ivʗ4 = iv;
    expectPanic(t, [GoFunc("testFIPS140Only.func4")] () => {
        cipher.NewCFBDecrypter(aesBlockʗ2, ivʗ4);
    });

    cipher.NewCTR(aesBlock, iv);
    var ivʗ5 = iv;
    var notAESBlockʗ3 = notAESBlock;
    expectPanic(t, [GoFunc("testFIPS140Only.func5")] () => {
        cipher.NewCTR(notAESBlockʗ3, ivʗ5);
    });

    var aesBlockʗ3 = aesBlock;
    var ivʗ6 = iv;
    expectPanic(t, [GoFunc("testFIPS140Only.func6")] () => {
        cipher.NewOFB(aesBlockʗ3, ivʗ6);
    });

    var (ᴛ1, ᴛ2) = cipher.NewGCM(aesBlock);
    var evalᴛ1 = errRet2(ᴛ1, ᴛ2);
    expectErr(t, evalᴛ1);
    var (ᴛ3, ᴛ4) = cipher.NewGCMWithNonceSize(aesBlock, 12);
    var evalᴛ2 = errRet2(ᴛ3, ᴛ4);
    expectErr(t, evalᴛ2);
    var (ᴛ5, ᴛ6) = cipher.NewGCMWithTagSize(aesBlock, 12);
    var evalᴛ3 = errRet2(ᴛ5, ᴛ6);
    expectErr(t, evalᴛ3);
    var (ᴛ7, ᴛ8) = cipher.NewGCMWithRandomNonce(aesBlock);
    var evalᴛ4 = errRet2(ᴛ7, ᴛ8);
    expectNoErr(t, evalᴛ4);

    var evalᴛ5 = new slice<byte>(8);
    var (ᴛ9, ᴛ10) = des.NewCipher(evalᴛ5);
    var evalᴛ6 = errRet2(ᴛ9, ᴛ10);
    expectErr(t, evalᴛ6);
    var evalᴛ7 = new slice<byte>(24);
    var (ᴛ11, ᴛ12) = des.NewTripleDESCipher(evalᴛ7);
    var evalᴛ8 = errRet2(ᴛ11, ᴛ12);
    expectErr(t, evalᴛ8);

    var evalᴛ9 = new slice<byte>(16);
    var (ᴛ13, ᴛ14) = rc4.NewCipher(evalᴛ9);
    var evalᴛ10 = errRet2(ᴛ13, ᴛ14);
    expectErr(t, evalᴛ10);

    var evalᴛ11 = new slice<byte>(chacha20poly1305.KeySize);
    var (ᴛ15, ᴛ16) = chacha20poly1305.New(evalᴛ11);
    var evalᴛ12 = errRet2(ᴛ15, ᴛ16);
    expectErr(t, evalᴛ12);
    var evalᴛ13 = new slice<byte>(chacha20poly1305.KeySize);
    var (ᴛ17, ᴛ18) = chacha20poly1305.NewX(evalᴛ13);
    var evalᴛ14 = errRet2(ᴛ17, ᴛ18);
    expectErr(t, evalᴛ14);

    expectPanic(t, [GoFunc("testFIPS140Only.func7")] () => {
        md5.New().Sum(default);
    });
    var evalᴛ15 = md5.New();
    var evalᴛ16 = new slice<byte>(16);
    var (ᴛ19, ᴛ20) = evalᴛ15.Write(evalᴛ16);
    var evalᴛ17 = errRet2(ᴛ19, ᴛ20);
    expectErr(t, evalᴛ17);
    expectPanic(t, [GoFunc("testFIPS140Only.func8")] () => {
        md5.Sum(slice<byte>("foo"u8));
    });

    expectPanic(t, [GoFunc("testFIPS140Only.func9")] () => {
        sha1.New().Sum(default);
    });
    var evalᴛ18 = sha1.New();
    var evalᴛ19 = new slice<byte>(16);
    var (ᴛ21, ᴛ22) = evalᴛ18.Write(evalᴛ19);
    var evalᴛ20 = errRet2(ᴛ21, ᴛ22);
    expectErr(t, evalᴛ20);
    expectPanic(t, [GoFunc("testFIPS140Only.func10")] () => {
        sha1.Sum(slice<byte>("foo"u8));
    });

    withApprovedHash([GoFunc("testFIPS140Only.func11")] (crypto.Hash h) => {
        h.New().Sum(default);
    });
    withNonApprovedHash([GoFunc("testFIPS140Only.func12")] (crypto.Hash h) => {
        expectPanic(t, [GoFunc("testFIPS140Only.func12.1")] () => {
            h.New().Sum(default);
        });
    });

    var evalᴛ21 = new slice<byte>(16);
    var (ᴛ23, ᴛ24) = pbkdf2.Key<hash.Hash>(sha256.New, passwordˢ, evalᴛ21, 1, 10);
    var evalᴛ22 = errRet2(ᴛ23, ᴛ24);
    expectErr(t, evalᴛ22);
    var evalᴛ23 = new slice<byte>(10);
    var (ᴛ25, ᴛ26) = pbkdf2.Key<hash.Hash>(sha256.New, passwordˢ, evalᴛ23, 1, 14);
    var evalᴛ24 = errRet2(ᴛ25, ᴛ26);
    expectErr(t, evalᴛ24);
    withNonApprovedHash([GoFunc("testFIPS140Only.func13")] (crypto.Hash h) => {
        var evalᴛ25 = new slice<byte>(16);
        var hʗ1 = h;

        var (ᴛ27, ᴛ28) = pbkdf2.Key<hash.Hash>(() => hʗ1.New(), passwordˢ, evalᴛ25, 1, 14);
        var evalᴛ26 = errRet2(ᴛ27, ᴛ28);
        expectErr(t, evalᴛ26);
    });
    withApprovedHash([MethodImpl(MethodImplOptions.NoInlining), GoFunc("testFIPS140Only.func14")] (crypto.Hash h) => {
        var evalᴛ27 = new slice<byte>(16);
        var hʗ2 = h;

        var (ᴛ29, ᴛ30) = pbkdf2.Key<hash.Hash>(() => hʗ2.New(), passwordˢ, evalᴛ27, 1, 14);
        var evalᴛ28 = errRet2(ᴛ29, ᴛ30);
        expectNoErr(t, evalᴛ28);
    });

    expectPanic(t, [GoFunc("testFIPS140Only.func15")] () => {
        hmac.New(sha256.New, new slice<byte>(10));
    });
    withNonApprovedHash([GoFunc("testFIPS140Only.func16")] (crypto.Hash h) => {
        expectPanic(t, [GoFunc("testFIPS140Only.func16.1")] () => {
            var hʗ3 = h;
            hmac.New(() => hʗ3.New(), new slice<byte>(16));
        });
    });
    withApprovedHash([GoFunc("testFIPS140Only.func17")] (crypto.Hash h) => {
        var hʗ4 = h;
        hmac.New(() => hʗ4.New(), new slice<byte>(16));
    });

    var evalᴛ29 = new slice<byte>(10);
    var (ᴛ31, ᴛ32) = hkdf.Key<hash.Hash>(sha256.New, evalᴛ29, default, ""u8, 16);
    var evalᴛ30 = errRet2(ᴛ31, ᴛ32);
    expectErr(t, evalᴛ30);
    withNonApprovedHash([GoFunc("testFIPS140Only.func18")] (crypto.Hash h) => {
        var evalᴛ31 = new slice<byte>(16);
        var hʗ5 = h;

        var (ᴛ33, ᴛ34) = hkdf.Key<hash.Hash>(() => hʗ5.New(), evalᴛ31, default, ""u8, 16);
        var evalᴛ32 = errRet2(ᴛ33, ᴛ34);
        expectErr(t, evalᴛ32);
    });
    withApprovedHash([MethodImpl(MethodImplOptions.NoInlining), GoFunc("testFIPS140Only.func19")] (crypto.Hash h) => {
        var evalᴛ33 = new slice<byte>(16);
        var hʗ6 = h;

        var (ᴛ35, ᴛ36) = hkdf.Key<hash.Hash>(() => hʗ6.New(), evalᴛ33, default, ""u8, 16);
        var evalᴛ34 = errRet2(ᴛ35, ᴛ36);
        expectNoErr(t, evalᴛ34);
    });

    var evalᴛ35 = new slice<byte>(10);
    var (ᴛ37, ᴛ38) = hkdf.Extract<hash.Hash>(sha256.New, evalᴛ35, default);
    var evalᴛ36 = errRet2(ᴛ37, ᴛ38);
    expectErr(t, evalᴛ36);
    withNonApprovedHash([GoFunc("testFIPS140Only.func20")] (crypto.Hash h) => {
        var evalᴛ37 = new slice<byte>(16);
        var hʗ7 = h;

        var (ᴛ39, ᴛ40) = hkdf.Extract<hash.Hash>(() => hʗ7.New(), evalᴛ37, default);
        var evalᴛ38 = errRet2(ᴛ39, ᴛ40);
        expectErr(t, evalᴛ38);
    });
    withApprovedHash([MethodImpl(MethodImplOptions.NoInlining), GoFunc("testFIPS140Only.func21")] (crypto.Hash h) => {
        var evalᴛ39 = new slice<byte>(16);
        var hʗ8 = h;

        var (ᴛ41, ᴛ42) = hkdf.Extract<hash.Hash>(() => hʗ8.New(), evalᴛ39, default);
        var evalᴛ40 = errRet2(ᴛ41, ᴛ42);
        expectNoErr(t, evalᴛ40);
    });

    var evalᴛ41 = new slice<byte>(10);
    var (ᴛ43, ᴛ44) = hkdf.Expand<hash.Hash>(sha256.New, evalᴛ41, ""u8, 16);
    var evalᴛ42 = errRet2(ᴛ43, ᴛ44);
    expectErr(t, evalᴛ42);
    withNonApprovedHash([GoFunc("testFIPS140Only.func22")] (crypto.Hash h) => {
        var evalᴛ43 = new slice<byte>(16);
        var hʗ9 = h;

        var (ᴛ45, ᴛ46) = hkdf.Expand<hash.Hash>(() => hʗ9.New(), evalᴛ43, ""u8, 16);
        var evalᴛ44 = errRet2(ᴛ45, ᴛ46);
        expectErr(t, evalᴛ44);
    });
    withApprovedHash([MethodImpl(MethodImplOptions.NoInlining), GoFunc("testFIPS140Only.func23")] (crypto.Hash h) => {
        var evalᴛ45 = new slice<byte>(16);
        var hʗ10 = h;

        var (ᴛ47, ᴛ48) = hkdf.Expand<hash.Hash>(() => hʗ10.New(), evalᴛ45, ""u8, 16);
        var evalᴛ46 = errRet2(ᴛ47, ᴛ48);
        expectNoErr(t, evalᴛ46);
    });

    var (ᴛ49, ᴛ50) = rand.Prime(rand.Reader, 10);
    var evalᴛ47 = errRet2(ᴛ49, ᴛ50);
    expectErr(t, evalᴛ47);

    var evalᴛ48 = dsa.GenerateParameters(Ꮡ(new dsa.Parameters()), rand.Reader, dsa.L1024N160);
    expectErr(t, evalᴛ48);
    var evalᴛ49 = dsa.GenerateKey(Ꮡ(new dsa.PrivateKey()), rand.Reader);
    expectErr(t, evalᴛ49);
    var evalᴛ50 = new slice<byte>(16);
    var (ᴛ51, ᴛ52, ᴛ53) = dsa.Sign(rand.Reader, Ꮡ(new dsa.PrivateKey()), evalᴛ50);
    var evalᴛ51 = errRet3(ᴛ51, ᴛ52, ᴛ53);
    expectErr(t, evalᴛ51);
    expectPanic(t, [GoFunc("testFIPS140Only.func24")] () => {
        dsa.Verify(Ꮡ(new dsa.PublicKey()), new slice<byte>(16), big.NewInt(1), big.NewInt(1));
    });

    var evalᴛ52 = ecdh.X25519();
    var (ᴛ54, ᴛ55) = evalᴛ52.GenerateKey(rand.Reader);
    var evalᴛ53 = errRet2(ᴛ54, ᴛ55);
    expectErr(t, evalᴛ53);
    var evalᴛ54 = ecdh.X25519();
    var evalᴛ55 = new slice<byte>(32);
    var (ᴛ56, ᴛ57) = evalᴛ54.NewPrivateKey(evalᴛ55);
    var evalᴛ56 = errRet2(ᴛ56, ᴛ57);
    expectErr(t, evalᴛ56);
    var evalᴛ57 = ecdh.X25519();
    var evalᴛ58 = new slice<byte>(32);
    var (ᴛ58, ᴛ59) = evalᴛ57.NewPublicKey(evalᴛ58);
    var evalᴛ59 = errRet2(ᴛ58, ᴛ59);
    expectErr(t, evalᴛ59);
    foreach (var (_, curve) in range(slice<ecdh.Curve>([ecdh.P256(), ecdh.P384(), ecdh.P521()]))) {
        var evalᴛ60 = new readerWrap(rand.Reader);
        var (ᴛ60, ᴛ61) = curve.GenerateKey(evalᴛ60);
        var evalᴛ61 = errRet2(ᴛ60, ᴛ61);
        expectErrIfCustomRand(t, evalᴛ61);
        var (kΔ1, errΔ1) = curve.GenerateKey(rand.Reader);
        if (errΔ1 != nil) {
            t.Fatal(errΔ1);
        }
        var evalᴛ62 = kΔ1.Bytes();
        var (ᴛ62, ᴛ63) = curve.NewPrivateKey(evalᴛ62);
        var evalᴛ63 = errRet2(ᴛ62, ᴛ63);
        expectNoErr(t, evalᴛ63);
        var evalᴛ64 = kΔ1.PublicKey();
        var evalᴛ65 = evalᴛ64.Bytes();
        var (ᴛ64, ᴛ65) = curve.NewPublicKey(evalᴛ65);
        var evalᴛ66 = errRet2(ᴛ64, ᴛ65);
        expectNoErr(t, evalᴛ66);
    }

    foreach (var (_, curve) in range(slice<elliptic.Curve>([elliptic.P256(), elliptic.P384(), elliptic.P521()]))) {
        var evalᴛ67 = new readerWrap(rand.Reader);
        var (ᴛ66, ᴛ67) = ecdsa.GenerateKey(curve, evalᴛ67);
        var evalᴛ68 = errRet2(ᴛ66, ᴛ67);
        expectErrIfCustomRand(t, evalᴛ68);
        var (kΔ2, errΔ2) = ecdsa.GenerateKey(curve, rand.Reader);
        if (errΔ2 != nil) {
            t.Fatal(errΔ2);
        }

        var evalᴛ69 = new readerWrap(rand.Reader);
        var evalᴛ70 = new slice<byte>(32);
        var (ᴛ68, ᴛ69) = kΔ2.Sign(evalᴛ69, evalᴛ70, default);
        var evalᴛ71 = errRet2(ᴛ68, ᴛ69);
        expectErrIfCustomRand(t, evalᴛ71);
        var evalᴛ72 = new readerWrap(rand.Reader);
        var evalᴛ73 = new slice<byte>(32);
        var (ᴛ70, ᴛ71) = ecdsa.SignASN1(evalᴛ72, kΔ2, evalᴛ73);
        var evalᴛ74 = errRet2(ᴛ70, ᴛ71);
        expectErrIfCustomRand(t, evalᴛ74);
        var evalᴛ75 = new readerWrap(rand.Reader);
        var evalᴛ76 = new slice<byte>(32);
        var (ᴛ72, ᴛ73, ᴛ74) = ecdsa.Sign(evalᴛ75, kΔ2, evalᴛ76);
        var evalᴛ77 = errRet3(ᴛ72, ᴛ73, ᴛ74);
        expectErrIfCustomRand(t, evalᴛ77);
        var evalᴛ78 = new slice<byte>(32);
        var (ᴛ75, ᴛ76) = kΔ2.Sign(rand.Reader, evalᴛ78, default);
        var evalᴛ79 = errRet2(ᴛ75, ᴛ76);
        expectNoErr(t, evalᴛ79);
        var evalᴛ80 = new slice<byte>(32);
        var (ᴛ77, ᴛ78) = ecdsa.SignASN1(rand.Reader, kΔ2, evalᴛ80);
        var evalᴛ81 = errRet2(ᴛ77, ᴛ78);
        expectNoErr(t, evalᴛ81);
        var evalᴛ82 = new slice<byte>(32);
        var (ᴛ79, ᴛ80, ᴛ81) = ecdsa.Sign(rand.Reader, kΔ2, evalᴛ82);
        var evalᴛ83 = errRet3(ᴛ79, ᴛ80, ᴛ81);
        expectNoErr(t, evalᴛ83);

        var kʗ1 = kΔ2;
        withNonApprovedHash([GoFunc("testFIPS140Only.func25")] (crypto.Hash h) => {
            var evalᴛ84 = h.Size();
            var evalᴛ85 = new slice<byte>(evalᴛ84);
            var (ᴛ82, ᴛ83) = kʗ1.Sign(default, evalᴛ85, h);
            var evalᴛ86 = errRet2(ᴛ82, ᴛ83);
            expectErr(t, evalᴛ86);
        });
        var kʗ2 = kΔ2;
        withApprovedHash([MethodImpl(MethodImplOptions.NoInlining), GoFunc("testFIPS140Only.func26")] (crypto.Hash h) => {
            var evalᴛ87 = h.Size();
            var evalᴛ88 = new slice<byte>(evalᴛ87);
            var (ᴛ84, ᴛ85) = kʗ2.Sign(default, evalᴛ88, h);
            var evalᴛ89 = errRet2(ᴛ84, ᴛ85);
            expectNoErr(t, evalᴛ89);
        });
    }
    var customCurve = Ꮡ(new elliptic.CurveParams(Name: "custom", P: big.NewInt(1)));
    var (ᴛ86, ᴛ87) = ecdsa.GenerateKey(new elliptic.CurveParamsжCurve(customCurve), rand.Reader);
    var evalᴛ90 = errRet2(ᴛ86, ᴛ87);
    expectErr(t, evalᴛ90);

    (_, var ed25519Key, err) = ed25519.GenerateKey(rand.Reader);
    if (err != nil) {
        t.Fatal(err);
    }
    var evalᴛ91 = new slice<byte>(32);
    var (ᴛ88, ᴛ89) = ed25519Key.Sign(default, evalᴛ91, (crypto.Hash)0);
    var evalᴛ92 = errRet2(ᴛ88, ᴛ89);
    expectNoErr(t, evalᴛ92);
    var evalᴛ93 = new slice<byte>(64);
    var (ᴛ90, ᴛ91) = ed25519Key.Sign(default, evalᴛ93, crypto.SHA512);
    var evalᴛ94 = errRet2(ᴛ90, ᴛ91);
    expectNoErr(t, evalᴛ94);
    // ed25519ctx is not allowed (but ed25519ph with context is).
    var evalᴛ95 = new slice<byte>(32);
    var evalᴛ96 = Ꮡ(new ed25519.Options(
        Context: "test"
    ));
    var (ᴛ92, ᴛ93) = ed25519Key.Sign(default, evalᴛ95, new ed25519_OptionsжSignerOpts(evalᴛ96));
    var evalᴛ97 = errRet2(ᴛ92, ᴛ93);
    expectErr(t, evalᴛ97);
    var evalᴛ98 = new slice<byte>(64);
    var evalᴛ99 = Ꮡ(new ed25519.Options(
        Hash: crypto.SHA512, Context: "test"
    ));
    var (ᴛ94, ᴛ95) = ed25519Key.Sign(default, evalᴛ98, new ed25519_OptionsжSignerOpts(evalᴛ99));
    var evalᴛ100 = errRet2(ᴛ94, ᴛ95);
    expectNoErr(t, evalᴛ100);
    var evalᴛ101 = new slice<byte>(64);
    var evalᴛ102 = Ꮡ(new ed25519.Options(
        Hash: crypto.SHA512
    ));
    var (ᴛ96, ᴛ97) = ed25519Key.Sign(default, evalᴛ101, new ed25519_OptionsжSignerOpts(evalᴛ102));
    var evalᴛ103 = errRet2(ᴛ96, ᴛ97);
    expectNoErr(t, evalᴛ103);

    var (ᴛ98, ᴛ99) = rsa.GenerateMultiPrimeKey(rand.Reader, 3, 2048);
    var evalᴛ104 = errRet2(ᴛ98, ᴛ99);
    expectErr(t, evalᴛ104);
    var (ᴛ100, ᴛ101) = rsa.GenerateKey(rand.Reader, 1024);
    var evalᴛ105 = errRet2(ᴛ100, ᴛ101);
    expectErr(t, evalᴛ105);
    var (ᴛ102, ᴛ103) = rsa.GenerateKey(rand.Reader, 2049);
    var evalᴛ106 = errRet2(ᴛ102, ᴛ103);
    expectErr(t, evalᴛ106);
    var evalᴛ107 = new readerWrap(rand.Reader);
    var (ᴛ104, ᴛ105) = rsa.GenerateKey(evalᴛ107, 2048);
    var evalᴛ108 = errRet2(ᴛ104, ᴛ105);
    expectErrIfCustomRand(t, evalᴛ108);
    (var rsaKey, err) = rsa.GenerateKey(rand.Reader, 2048);
    expectNoErr(t, err);

    var smallKey = parseKey(testingKey(beginRsaTestingKeyˢ));

    var evalᴛ109 = new slice<byte>(32);
    var (ᴛ106, ᴛ107) = rsaKey.Sign(rand.Reader, evalᴛ109, crypto.SHA256);
    var evalᴛ110 = errRet2(ᴛ106, ᴛ107);
    expectNoErr(t, evalᴛ110);
    var evalᴛ111 = new slice<byte>(32);
    var (ᴛ108, ᴛ109) = smallKey.Sign(rand.Reader, evalᴛ111, crypto.SHA256);
    var evalᴛ112 = errRet2(ᴛ108, ᴛ109);
    expectErr(t, evalᴛ112);
    var evalᴛ113 = new slice<byte>(20);
    var (ᴛ110, ᴛ111) = rsaKey.Sign(rand.Reader, evalᴛ113, crypto.SHA1);
    var evalᴛ114 = errRet2(ᴛ110, ᴛ111);
    expectErr(t, evalᴛ114);
    // rand is always ignored for PKCS1v15 signing
    var evalᴛ115 = new readerWrap(rand.Reader);
    var evalᴛ116 = new slice<byte>(32);
    var (ᴛ112, ᴛ113) = rsaKey.Sign(evalᴛ115, evalᴛ116, crypto.SHA256);
    var evalᴛ117 = errRet2(ᴛ112, ᴛ113);
    expectNoErr(t, evalᴛ117);

    (var sigPKCS1v15, err) = rsa.SignPKCS1v15(rand.Reader, rsaKey, crypto.SHA256, new slice<byte>(32));
    expectNoErr(t, err);
    var evalᴛ118 = new slice<byte>(32);
    var (ᴛ114, ᴛ115) = rsa.SignPKCS1v15(rand.Reader, smallKey, crypto.SHA256, evalᴛ118);
    var evalᴛ119 = errRet2(ᴛ114, ᴛ115);
    expectErr(t, evalᴛ119);
    var evalᴛ120 = new slice<byte>(20);
    var (ᴛ116, ᴛ117) = rsa.SignPKCS1v15(rand.Reader, rsaKey, crypto.SHA1, evalᴛ120);
    var evalᴛ121 = errRet2(ᴛ116, ᴛ117);
    expectErr(t, evalᴛ121);
    // rand is always ignored for PKCS1v15 signing
    var evalᴛ122 = new readerWrap(rand.Reader);
    var evalᴛ123 = new slice<byte>(32);
    var (ᴛ118, ᴛ119) = rsa.SignPKCS1v15(evalᴛ122, rsaKey, crypto.SHA256, evalᴛ123);
    var evalᴛ124 = errRet2(ᴛ118, ᴛ119);
    expectNoErr(t, evalᴛ124);

    var evalᴛ125 = new slice<byte>(32);
    var evalᴛ126 = rsa.VerifyPKCS1v15(rsaKey.ᏑPublicKey, crypto.SHA256, evalᴛ125, sigPKCS1v15);
    expectNoErr(t, evalᴛ126);
    var evalᴛ127 = new slice<byte>(32);
    var evalᴛ128 = rsa.VerifyPKCS1v15(smallKey.ᏑPublicKey, crypto.SHA256, evalᴛ127, sigPKCS1v15);
    expectErr(t, evalᴛ128);
    var evalᴛ129 = new slice<byte>(20);
    var evalᴛ130 = rsa.VerifyPKCS1v15(rsaKey.ᏑPublicKey, crypto.SHA1, evalᴛ129, sigPKCS1v15);
    expectErr(t, evalᴛ130);

    (var sigPSS, err) = rsa.SignPSS(rand.Reader, rsaKey, crypto.SHA256, new slice<byte>(32), nil);
    expectNoErr(t, err);
    var evalᴛ131 = new slice<byte>(32);
    var (ᴛ120, ᴛ121) = rsa.SignPSS(rand.Reader, smallKey, crypto.SHA256, evalᴛ131, nil);
    var evalᴛ132 = errRet2(ᴛ120, ᴛ121);
    expectErr(t, evalᴛ132);
    var evalᴛ133 = new slice<byte>(20);
    var (ᴛ122, ᴛ123) = rsa.SignPSS(rand.Reader, rsaKey, crypto.SHA1, evalᴛ133, nil);
    var evalᴛ134 = errRet2(ᴛ122, ᴛ123);
    expectErr(t, evalᴛ134);
    var evalᴛ135 = new readerWrap(rand.Reader);
    var evalᴛ136 = new slice<byte>(32);
    var (ᴛ124, ᴛ125) = rsa.SignPSS(evalᴛ135, rsaKey, crypto.SHA256, evalᴛ136, nil);
    var evalᴛ137 = errRet2(ᴛ124, ᴛ125);
    expectErr(t, evalᴛ137);

    var evalᴛ138 = new slice<byte>(32);
    var evalᴛ139 = rsa.VerifyPSS(rsaKey.ᏑPublicKey, crypto.SHA256, evalᴛ138, sigPSS, nil);
    expectNoErr(t, evalᴛ139);
    var evalᴛ140 = new slice<byte>(32);
    var evalᴛ141 = rsa.VerifyPSS(smallKey.ᏑPublicKey, crypto.SHA256, evalᴛ140, sigPSS, nil);
    expectErr(t, evalᴛ141);
    var evalᴛ142 = new slice<byte>(20);
    var evalᴛ143 = rsa.VerifyPSS(rsaKey.ᏑPublicKey, crypto.SHA1, evalᴛ142, sigPSS, nil);
    expectErr(t, evalᴛ143);

    var oaepMsg = new slice<byte>(32);
    (var oaepCiphertext, err) = rsa.EncryptOAEP(sha256.New(), rand.Reader, rsaKey.ᏑPublicKey, oaepMsg, default);
    expectNoErr(t, err);
    var evalᴛ144 = sha256.New();
    var (ᴛ126, ᴛ127) = rsa.EncryptOAEP(evalᴛ144, rand.Reader, smallKey.ᏑPublicKey, oaepMsg, default);
    var evalᴛ145 = errRet2(ᴛ126, ᴛ127);
    expectErr(t, evalᴛ145);
    var evalᴛ146 = sha1.New();
    var (ᴛ128, ᴛ129) = rsa.EncryptOAEP(evalᴛ146, rand.Reader, rsaKey.ᏑPublicKey, oaepMsg, default);
    var evalᴛ147 = errRet2(ᴛ128, ᴛ129);
    expectErr(t, evalᴛ147);
    var evalᴛ148 = sha256.New();
    var evalᴛ149 = new readerWrap(rand.Reader);
    var (ᴛ130, ᴛ131) = rsa.EncryptOAEP(evalᴛ148, evalᴛ149, rsaKey.ᏑPublicKey, oaepMsg, default);
    var evalᴛ150 = errRet2(ᴛ130, ᴛ131);
    expectErr(t, evalᴛ150);
    var (ᴛ132, ᴛ133) = rsa.EncryptOAEPWithOptions(rand.Reader, rsaKey.ᏑPublicKey, oaepMsg, Ꮡ(new rsa.OAEPOptions(Hash: crypto.SHA256)));
    var evalᴛ151 = errRet2(ᴛ132, ᴛ133);
    expectNoErr(t, evalᴛ151);
    var oaepMsgʗ1 = oaepMsg;
    var rsaKeyʗ1 = rsaKey;
    withApprovedHash([MethodImpl(MethodImplOptions.NoInlining), GoFunc("testFIPS140Only.func27")] (crypto.Hash h) => {
        var (ᴛ134, ᴛ135) = rsa.EncryptOAEPWithOptions(rand.Reader, rsaKeyʗ1.ᏑPublicKey, oaepMsgʗ1, Ꮡ(new rsa.OAEPOptions(Hash: crypto.SHA256, MGFHash: h)));
        var evalᴛ152 = errRet2(ᴛ134, ᴛ135);
        expectNoErr(t, evalᴛ152);
    });
    var oaepMsgʗ2 = oaepMsg;
    var rsaKeyʗ2 = rsaKey;
    withNonApprovedHash([GoFunc("testFIPS140Only.func28")] (crypto.Hash h) => {
        var (ᴛ136, ᴛ137) = rsa.EncryptOAEPWithOptions(rand.Reader, rsaKeyʗ2.ᏑPublicKey, oaepMsgʗ2, Ꮡ(new rsa.OAEPOptions(Hash: h)));
        var evalᴛ153 = errRet2(ᴛ136, ᴛ137);
        expectErr(t, evalᴛ153);
        var (ᴛ138, ᴛ139) = rsa.EncryptOAEPWithOptions(rand.Reader, rsaKeyʗ2.ᏑPublicKey, oaepMsgʗ2, Ꮡ(new rsa.OAEPOptions(Hash: crypto.SHA256, MGFHash: h)));
        var evalᴛ154 = errRet2(ᴛ138, ᴛ139);
        expectErr(t, evalᴛ154);
    });

    var evalᴛ155 = sha256.New();
    var (ᴛ140, ᴛ141) = rsa.DecryptOAEP(evalᴛ155, default, rsaKey, oaepCiphertext, default);
    var evalᴛ156 = errRet2(ᴛ140, ᴛ141);
    expectNoErr(t, evalᴛ156);
    var evalᴛ157 = sha256.New();
    var (ᴛ142, ᴛ143) = rsa.DecryptOAEP(evalᴛ157, default, smallKey, oaepCiphertext, default);
    var evalᴛ158 = errRet2(ᴛ142, ᴛ143);
    expectErr(t, evalᴛ158);
    var evalᴛ159 = sha1.New();
    var (ᴛ144, ᴛ145) = rsa.DecryptOAEP(evalᴛ159, default, rsaKey, oaepCiphertext, default);
    var evalᴛ160 = errRet2(ᴛ144, ᴛ145);
    expectErr(t, evalᴛ160);
    var evalᴛ161 = Ꮡ(new rsa.OAEPOptions(Hash: crypto.SHA256));
    var (ᴛ146, ᴛ147) = rsaKey.Decrypt(default, oaepCiphertext, evalᴛ161);
    var evalᴛ162 = errRet2(ᴛ146, ᴛ147);
    expectNoErr(t, evalᴛ162);
    var oaepCiphertextʗ1 = oaepCiphertext;
    var rsaKeyʗ3 = rsaKey;
    withNonApprovedHash([GoFunc("testFIPS140Only.func29")] (crypto.Hash h) => {
        var evalᴛ163 = Ꮡ(new rsa.OAEPOptions(Hash: h));
        var (ᴛ148, ᴛ149) = rsaKeyʗ3.Decrypt(default, oaepCiphertextʗ1, evalᴛ163);
        var evalᴛ164 = errRet2(ᴛ148, ᴛ149);
        expectErr(t, evalᴛ164);
        var evalᴛ165 = Ꮡ(new rsa.OAEPOptions(Hash: crypto.SHA256, MGFHash: h));
        var (ᴛ150, ᴛ151) = rsaKeyʗ3.Decrypt(default, oaepCiphertextʗ1, evalᴛ165);
        var evalᴛ166 = errRet2(ᴛ150, ᴛ151);
        expectErr(t, evalᴛ166);
    });

    (var k, err) = mlkem.GenerateKey768();
    expectNoErr(t, err);
    var evalᴛ167 = k.EncapsulationKey();
    var evalᴛ168 = new slice<byte>(32);
    var (ᴛ152, ᴛ153, ᴛ154) = mlkemtest.Encapsulate768(evalᴛ167, evalᴛ168);
    var evalᴛ169 = errRet3(ᴛ152, ᴛ153, ᴛ154);
    expectErr(t, evalᴛ169);
    (var k1024, err) = mlkem.GenerateKey1024();
    expectNoErr(t, err);
    var evalᴛ170 = k1024.EncapsulationKey();
    var evalᴛ171 = new slice<byte>(32);
    var (ᴛ155, ᴛ156, ᴛ157) = mlkemtest.Encapsulate1024(evalᴛ170, evalᴛ171);
    var evalᴛ172 = errRet3(ᴛ155, ᴛ156, ᴛ157);
    expectErr(t, evalᴛ172);

    foreach (var (_, kem) in range(slice<hpke.KEM>([hpke.DHKEM(ecdh.P256()), hpke.DHKEM(ecdh.P384()), hpke.DHKEM(ecdh.P521()), hpke.MLKEM768(), hpke.MLKEM1024(), hpke.MLKEM768P256(), hpke.MLKEM1024P384(), hpke.MLKEM768X25519()
    ]))) {
        // allowed as hybrid
        var evalᴛ173 = kem.ID();
        var evalᴛ174 = fmt.Sprintf("HKPE KEM %04x"u8, evalᴛ173);
        var kemʗ1 = kem;
        t.Run(evalᴛ174, [GoFunc("testFIPS140Only.func30")] (ж<testing.T> tΔ1) => {
            var (kΔ3, errΔ3) = kemʗ1.GenerateKey();
            expectNoErr(tΔ1, errΔ3);
            var (ᴛ158, ᴛ159) = kemʗ1.DeriveKeyPair(new slice<byte>(64));
            expectNoErr(tΔ1, errRet2(ᴛ158, ᴛ159));
            (var kb, errΔ3) = kΔ3.Bytes();
            expectNoErr(tΔ1, errΔ3);
            var (ᴛ160, ᴛ161) = kemʗ1.NewPrivateKey(kb);
            expectNoErr(tΔ1, errRet2(ᴛ160, ᴛ161));
            var evalᴛ175 = kΔ3.PublicKey();
            var evalᴛ176 = evalᴛ175.Bytes();
            var (ᴛ162, ᴛ163) = kemʗ1.NewPublicKey(evalᴛ176);
            expectNoErr(tΔ1, errRet2(ᴛ162, ᴛ163));
            if (Δfips140.Version() == "v1.0.0"u8) {
                tΔ1.Skip(fips1403ModuleV100Doesˢ);
            }
            (var c, errΔ3) = hpke.Seal(kΔ3.PublicKey(), hpke.HKDFSHA256(), hpke.AES128GCM(), default, default);
            expectNoErr(tΔ1, errΔ3);
            (_, errΔ3) = hpke.Open(kΔ3, hpke.HKDFSHA256(), hpke.AES128GCM(), default, c);
            expectNoErr(tΔ1, errΔ3);
        });
    }
    var evalᴛ177 = ecdh.X25519();
    var evalᴛ178 = hpke.DHKEM(evalᴛ177);
    var (ᴛ164, ᴛ165) = evalᴛ178.GenerateKey();
    var evalᴛ179 = errRet2(ᴛ164, ᴛ165);
    expectErr(t, evalᴛ179);
    var evalᴛ180 = ecdh.X25519();
    var evalᴛ181 = hpke.DHKEM(evalᴛ180);
    var evalᴛ182 = new slice<byte>(64);
    var (ᴛ166, ᴛ167) = evalᴛ181.DeriveKeyPair(evalᴛ182);
    var evalᴛ183 = errRet2(ᴛ166, ᴛ167);
    expectErr(t, evalᴛ183);
    var evalᴛ184 = ecdh.X25519();
    var evalᴛ185 = hpke.DHKEM(evalᴛ184);
    var evalᴛ186 = new slice<byte>(32);
    var (ᴛ168, ᴛ169) = evalᴛ185.NewPrivateKey(evalᴛ186);
    var evalᴛ187 = errRet2(ᴛ168, ᴛ169);
    expectErr(t, evalᴛ187);
    var evalᴛ188 = ecdh.X25519();
    var evalᴛ189 = hpke.DHKEM(evalᴛ188);
    var evalᴛ190 = new slice<byte>(32);
    var (ᴛ170, ᴛ171) = evalᴛ189.NewPublicKey(evalᴛ190);
    var evalᴛ191 = errRet2(ᴛ170, ᴛ171);
    expectErr(t, evalᴛ191);
    (var hpkeK, err) = hpke.MLKEM768().GenerateKey();
    expectNoErr(t, err);
    var evalᴛ192 = hpkeK.PublicKey();
    var evalᴛ193 = hpke.HKDFSHA256();
    var evalᴛ194 = hpke.ChaCha20Poly1305();
    var (ᴛ172, ᴛ173) = hpke.Seal(evalᴛ192, evalᴛ193, evalᴛ194, default, default);
    var evalᴛ195 = errRet2(ᴛ172, ᴛ173);
    expectErr(t, evalᴛ195);
    var evalᴛ196 = hpke.HKDFSHA256();
    var evalᴛ197 = hpke.ChaCha20Poly1305();
    var evalᴛ198 = new slice<byte>(2000);
    var (ᴛ174, ᴛ175) = hpke.Open(hpkeK, evalᴛ196, evalᴛ197, default, evalᴛ198);
    var evalᴛ199 = errRet2(ᴛ174, ᴛ175);
    expectErr(t, evalᴛ199);

    // fips140=only mode should prevent any operation that would make the FIPS
    // 140-3 module set its service indicator to false.
    if (!Δfips140.ServiceIndicator()) {
        t.Errorf("service indicator not set");
    }
}

partial struct blockWrap {
    /*embed*/ public go.crypto.cipher_package.Block Block;
}

partial struct readerWrap {
    /*embed*/ public io_package.Reader Reader;
}

internal static void withApprovedHash(Action<crypto.Hash> f) {
    f(crypto.SHA224);
    f(crypto.SHA256);
    f(crypto.SHA384);
    f(crypto.SHA512);
    f(crypto.SHA3_224);
    f(crypto.SHA3_256);
    f(crypto.SHA3_384);
    f(crypto.SHA3_512);
    f(crypto.SHA512_224);
    f(crypto.SHA512_256);
}

internal static void withNonApprovedHash(Action<crypto.Hash> f) {
    f(crypto.MD5);
    f(crypto.SHA1);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static ref readonly @string fips140Onlyˢ => ref fips140Onlyˢᵇ;
private static readonly @string fips140Onlyˢᵇ = "FIPS 140-only"u8;

internal static void expectPanic(ж<testing.T> t, Action f) { GoFrame ᒐ = default; try {
    t.Helper();
    defer([GoFunc("expectPanic.func1")] () => {
        t.Helper();
        var err = recover(); if (err == nil) {
            t.Errorf("expected panic");
        } else {
            var (s, ok) = err._<@string>(ᐧ); if (!ok || !strings.Contains(s, fips140Onlyˢ)) {
                t.Errorf("unexpected panic: %v", err);
            }
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static ж<godebug.Setting> cryptocustomrand = godebug.New("cryptocustomrand");

internal static void expectErr(ж<testing.T> t, error err) {
    t.Helper();
    if (err == nil) {
        t.Errorf("expected error");
    } else if (!strings.Contains(err.Error(), fips140Onlyˢ)) {
        t.Errorf("unexpected error: %v", err);
    }
}

internal static partial void expectNoErr(ж<testing.T> t, error err) {
    t.Helper();
    if (err != nil) {
        t.Errorf("unexpected error: %v", err);
    }
}

internal static void expectErrIfCustomRand(ж<testing.T> t, error err) {
    t.Helper();
    if (cryptocustomrand.Value() == "1"u8) {
        expectErr(t, err);
    } else {
        expectNoErr(t, err);
    }
}

internal static error errRet2<T>(T _, error err) {
    return err;
}

internal static error errRet3<T>(T _Δp0, T _Δp1, error err) {
    return err;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static ref readonly @string testingKeyˢ => ref testingKeyˢᵇ;
private static readonly @string testingKeyˢᵇ = "TESTING KEY"u8;
private static ref readonly @string privateKeyˢ => ref privateKeyˢᵇ;
private static readonly @string privateKeyˢᵇ = "PRIVATE KEY"u8;

internal static @string testingKey(@string s) { return strings.ReplaceAll(s, testingKeyˢ, privateKeyˢ); }

internal static ж<rsa.PrivateKey> parseKey(@string s) {
    var (p, _) = pem.Decode(slice<byte>(s));
    var (k, err) = x509.ParsePKCS1PrivateKey(p.Bytes);
    if (err != nil) {
        throw panic(err);
    }
    return k;
}

} // end fips140only_test_package
