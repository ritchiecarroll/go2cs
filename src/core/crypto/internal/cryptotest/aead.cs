// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.crypto.@internal;

using bytes = bytes_package;
using cipher = go.crypto.cipher_package;
using fmt = fmt_package;
using testing = testing_package;
using go.crypto;
using io = io_package;

partial class cryptotest_package {

internal static slice<nint> lengths = [0, 156, 8192, 8193, 8208];

// MakeAEAD returns a cipher.AEAD instance.
//
// Multiple calls to MakeAEAD must return equivalent instances, so for example
// the key must be fixed.
public delegate (cipher.AEAD, error) MakeAEAD();

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static ref readonly @string roundtripˢ => ref roundtripˢᵇ;
private static readonly @string roundtripˢᵇ = "Roundtrip"u8;
private static ref readonly @string outOfBoundsˢ => ref outOfBoundsˢᵇ;
private static readonly @string outOfBoundsˢᵇ = "OutOfBounds"u8;
private static ref readonly @string v1280ˢ => ref v1280ˢᵇ;
private static readonly @string v1280ˢᵇ = "v1.28.0"u8;
private static ref readonly @string inputNotModifiedˢ => ref inputNotModifiedˢᵇ;
private static readonly @string inputNotModifiedˢᵇ = "InputNotModified"u8;
private static ref readonly @string sealˢ => ref sealˢᵇ;
private static readonly @string sealˢᵇ = "Seal"u8;
private static ref readonly @string openˢ => ref openˢᵇ;
private static readonly @string openˢᵇ = "Open"u8;
private static ref readonly @string bufferOverlapˢ => ref bufferOverlapˢᵇ;
private static readonly @string bufferOverlapˢᵇ = "BufferOverlap"u8;
private static ref readonly @string invalidBufferOverlapˢ => ref invalidBufferOverlapˢᵇ;
private static readonly @string invalidBufferOverlapˢᵇ = "invalid buffer overlap"u8;
private static ref readonly @string appendDstˢ => ref appendDstˢᵇ;
private static readonly @string appendDstˢᵇ = "AppendDst"u8;
private static ref readonly @string wrongNonceˢ => ref wrongNonceˢᵇ;
private static readonly @string wrongNonceˢᵇ = "WrongNonce"u8;
private static readonly object aeadDoesNotUseANonceˢ = (@string)"AEAD does not use a nonce"u8;
private static ref readonly @string wrongAddDataˢ => ref wrongAddDataˢᵇ;
private static readonly @string wrongAddDataˢᵇ = "WrongAddData"u8;
private static ref readonly @string wrongCiphertextˢ => ref wrongCiphertextˢᵇ;
private static readonly @string wrongCiphertextˢᵇ = "WrongCiphertext"u8;

// TestAEAD performs a set of tests on cipher.AEAD implementations, checking
// the documented requirements of NonceSize, Overhead, Seal and Open.
public static void TestAEAD(ж<testing.T> t, MakeAEAD mAEAD) {
    var (aead, err) = mAEAD();
    if (err != nil) {
        t.Fatal(err);
    }

    var aeadʗ1 = aead;
    t.Run(roundtripˢ, [GoFunc("TestAEAD.func1")] (ж<testing.T> tΔ1) => {
        // Test all combinations of plaintext and additional data lengths.
        foreach (var (_, ptLen) in range(lengths)) {
            foreach (var (_, adLen) in range(lengths)) {
                var aeadʗ2 = aeadʗ1;
                tΔ1.Run(fmt.Sprintf("Plaintext-Length=%d,AddData-Length=%d"u8, ptLen, adLen), [GoFunc("TestAEAD.func1.1")] (ж<testing.T> tΔ2) => {
                    var rng = newRandReader(tΔ2);

                    var nonce = new slice<byte>(aeadʗ2.NonceSize());
                    rng.Read(nonce);

                    var (before, addData) = (new slice<byte>(adLen), new slice<byte>(ptLen));
                    rng.Read(before);
                    rng.Read(addData);

                    var ciphertext = sealMsg(tΔ2, aeadʗ2, default, nonce, before, addData);
                    var after = openWithoutError(tΔ2, aeadʗ2, default, nonce, ciphertext, addData);

                    if (!bytes.Equal(after, before)) {
                        tΔ2.Errorf("plaintext is different after a seal/open cycle; got %s, want %s", truncateHex(after), truncateHex(before));
                    }
                });
            }
        }
    });

    var aeadʗ3 = aead;
    t.Run(outOfBoundsˢ, [GoFunc("TestAEAD.func2")] (ж<testing.T> tΔ3) => {
        // v1.26.0 and earlier have a harmless ciphertext overread/write in
        // short-tag (not FIPS 140 Approved) AES-GCM.
        MustMinimumFIPS140ModuleVersion(new testing_TжTB(tΔ3), v1280ˢ);
        // boundaryLengths covers every offset within an AES block, as well as the tail
        // of a multi-block message, since that's where implementations handle partial
        // blocks, and are most likely to access memory past the end of a buffer.
        slice<nint> boundaryLengths = slice<nint>([
            0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15,
            16, 17, 18, 127, 128, 129, 130, 131, 156, 8193
        ]);
        foreach (var (_, ptLen) in range(boundaryLengths)) {
            var aeadʗ4 = aeadʗ3;
            tΔ3.Run(fmt.Sprintf("Plaintext-Length=%d"u8, ptLen), [GoFunc("TestAEAD.func2.1")] (ж<testing.T> tΔ4) => {
                var rng = newRandReader(tΔ4);

                var nonce = new slice<byte>(aeadʗ4.NonceSize());
                rng.Read(nonce);

                var (plaintext, addData) = (new slice<byte>(ptLen), new slice<byte>(16));
                rng.Read(plaintext);
                rng.Read(addData);

                // Run a seal/open cycle with every buffer placed against an
                // inaccessible page, so that any access past the end of a
                // buffer (Boundary=End) or before its start (Boundary=Start)
                // faults, rather than silently landing in adjacent memory.
                foreach (var (_, boundary) in range(slice<@string>(["Start", "End"]))) {
                    var addDataʗ1 = addData;
                    var aeadʗ5 = aeadʗ4;
                    var nonceʗ1 = nonce;
                    var plaintextʗ1 = plaintext;
                    tΔ4.Run("Boundary="u8 + boundary, [GoFunc("TestAEAD.func2.1.1")] (ж<testing.T> tΔ5) => {
                        [GoFunc("TestAEAD.func2.1.1.1")] slice<byte> guarded(slice<byte> b) {
                            var (start, end) = BoundarySlices(tΔ5, len(b));
                            if (boundary == "Start"u8) {
                                copy(start, b);
                                return start;
                            }
                            copy(end, b);
                            return end;
                        }

                        var (src, ad) = (guarded(plaintextʗ1), guarded(addDataʗ1));
                        var evalᴛ1 = aeadʗ5.Overhead();
                        var dst = guarded(new slice<byte>(ptLen + evalᴛ1));

                        var ciphertext = sealMsg(tΔ5, aeadʗ5, dst[..0], nonceʗ1, src, ad);

                        var evalᴛ2 = guarded(plaintextʗ1);
                        var after = openWithoutError(tΔ5, aeadʗ5, evalᴛ2[..0], nonceʗ1, ciphertext, ad);
                        if (!bytes.Equal(after, plaintextʗ1)) {
                            var evalᴛ3 = truncateHex(after);
                            var evalᴛ4 = truncateHex(plaintextʗ1);
                            tΔ5.Errorf("plaintext is different after a seal/open cycle; got %s, want %s", evalᴛ3, evalᴛ4);
                        }
                    });
                }
            });
        }
    });

    var aeadʗ6 = aead;
    t.Run(inputNotModifiedˢ, [GoFunc("TestAEAD.func3")] (ж<testing.T> tΔ6) => {
        // Test all combinations of plaintext and additional data lengths.
        foreach (var (_, ptLen) in range(lengths)) {
            foreach (var (_, adLen) in range(lengths)) {
                var aeadʗ7 = aeadʗ6;
                tΔ6.Run(fmt.Sprintf("Plaintext-Length=%d,AddData-Length=%d"u8, ptLen, adLen), [GoFunc("TestAEAD.func3.1")] (ж<testing.T> tΔ7) => {
                    var aeadʗ8 = aeadʗ7;
                    tΔ7.Run(sealˢ, [GoFunc("TestAEAD.func3.1.1")] (ж<testing.T> tΔ8) => {
                        var rng = newRandReader(tΔ8);

                        var nonce = new slice<byte>(aeadʗ8.NonceSize());
                        rng.Read(nonce);

                        var (src, before) = (new slice<byte>(ptLen), new slice<byte>(ptLen));
                        rng.Read(src);
                        copy(before, src);

                        var addData = new slice<byte>(adLen);
                        rng.Read(addData);

                        sealMsg(tΔ8, aeadʗ8, default, nonce, src, addData);
                        if (!bytes.Equal(src, before)) {
                            tΔ8.Errorf("Seal modified src; got %s, want %s", truncateHex(src), truncateHex(before));
                        }
                    });

                    var aeadʗ9 = aeadʗ7;
                    tΔ7.Run(openˢ, [GoFunc("TestAEAD.func3.1.2")] (ж<testing.T> tΔ9) => {
                        var rng = newRandReader(tΔ9);

                        var nonce = new slice<byte>(aeadʗ9.NonceSize());
                        rng.Read(nonce);

                        var (plaintext, addData) = (new slice<byte>(ptLen), new slice<byte>(adLen));
                        rng.Read(plaintext);
                        rng.Read(addData);

                        // Record the ciphertext that shouldn't be modified as the input of
                        // Open.
                        var ciphertext = sealMsg(tΔ9, aeadʗ9, default, nonce, plaintext, addData);
                        var before = new slice<byte>(len(ciphertext));
                        copy(before, ciphertext);

                        openWithoutError(tΔ9, aeadʗ9, default, nonce, ciphertext, addData);
                        if (!bytes.Equal(ciphertext, before)) {
                            tΔ9.Errorf("Open modified src; got %s, want %s", truncateHex(ciphertext), truncateHex(before));
                        }
                    });
                });
            }
        }
    });

    var aeadʗ10 = aead;
    t.Run(bufferOverlapˢ, [GoFunc("TestAEAD.func4")] (ж<testing.T> tΔ10) => {
        // Test all combinations of plaintext and additional data lengths.
        foreach (var (_, ptLen) in range(lengths)) {
            if (ptLen <= 1) { // We need enough room for an inexact overlap to occur.
                continue;
            }
            foreach (var (_, adLen) in range(lengths)) {
                var aeadʗ11 = aeadʗ10;
                tΔ10.Run(fmt.Sprintf("Plaintext-Length=%d,AddData-Length=%d"u8, ptLen, adLen), [GoFunc("TestAEAD.func4.1")] (ж<testing.T> tΔ11) => {
                    var aeadʗ12 = aeadʗ11;
                    tΔ11.Run(sealˢ, [GoFunc("TestAEAD.func4.1.1")] (ж<testing.T> tΔ12) => {
                        var rng = newRandReader(tΔ12);

                        var nonce = new slice<byte>(aeadʗ12.NonceSize());
                        rng.Read(nonce);

                        // Make a buffer that can hold a plaintext and ciphertext as we
                        // overlap their slices to check for panic on inexact overlaps.
                        var evalᴛ5 = aeadʗ12.Overhead();
                        nint ctLen = ptLen + evalᴛ5;
                        var buff = new slice<byte>(ptLen + ctLen);
                        rng.Read(buff);

                        var addData = new slice<byte>(adLen);
                        rng.Read(addData);

                        // Make plaintext and dst slices point to same array with inexact overlap.
                        ref var plaintext = ref heap<slice<byte>>(buff.slice(0, ptLen), out var Ꮡplaintext);
                        ref var dst = ref heap<slice<byte>>(buff[1..1], out var Ꮡdst); // Shift dst to not start at start of plaintext.
                        var addDataʗ2 = addData;
                        var aeadʗ13 = aeadʗ12;
                        var nonceʗ2 = nonce;
                        mustPanic(tΔ12, invalidBufferOverlapˢ, [GoFunc("TestAEAD.func4.1.1.1")] () => {
                            sealMsg(tΔ12, aeadʗ13, Ꮡdst.ValueSlot, nonceʗ2, Ꮡplaintext.ValueSlot, addDataʗ2);
                        });

                        // Only overlap on one byte
                        Ꮡplaintext.ValueSlot = buff.slice(0, ptLen);
                        Ꮡdst.ValueSlot = buff.slice(ptLen - 1, ptLen - 1);
                        var addDataʗ3 = addData;
                        var aeadʗ14 = aeadʗ12;
                        var nonceʗ3 = nonce;
                        mustPanic(tΔ12, invalidBufferOverlapˢ, [GoFunc("TestAEAD.func4.1.1.2")] () => {
                            sealMsg(tΔ12, aeadʗ14, Ꮡdst.ValueSlot, nonceʗ3, Ꮡplaintext.ValueSlot, addDataʗ3);
                        });
                    });

                    var aeadʗ15 = aeadʗ11;
                    tΔ11.Run(openˢ, [GoFunc("TestAEAD.func4.1.2")] (ж<testing.T> tΔ13) => {
                        var rng = newRandReader(tΔ13);

                        var nonce = new slice<byte>(aeadʗ15.NonceSize());
                        rng.Read(nonce);

                        // Create a valid ciphertext to test Open with.
                        var plaintext = new slice<byte>(ptLen);
                        rng.Read(plaintext);
                        var addData = new slice<byte>(adLen);
                        rng.Read(addData);
                        var validCT = sealMsg(tΔ13, aeadʗ15, default, nonce, plaintext, addData);

                        // Make a buffer that can hold a plaintext and ciphertext as we
                        // overlap their slices to check for panic on inexact overlaps.
                        var buff = new slice<byte>(ptLen + len(validCT));

                        // Make ciphertext and dst slices point to same array with inexact overlap.
                        ref var ciphertext = ref heap<slice<byte>>(buff.slice(0, len(validCT)), out var Ꮡciphertext);
                        copy(Ꮡciphertext.ValueSlot, validCT);
                        ref var dst = ref heap<slice<byte>>(buff[1..1], out var Ꮡdst); // Shift dst to not start at start of ciphertext.
                        var addDataʗ4 = addData;
                        var aeadʗ16 = aeadʗ15;
                        var nonceʗ4 = nonce;
                        mustPanic(tΔ13, invalidBufferOverlapˢ, [GoFunc("TestAEAD.func4.1.2.1")] () => {
                            aeadʗ16.Open(Ꮡdst.ValueSlot, nonceʗ4, Ꮡciphertext.ValueSlot, addDataʗ4);
                        });

                        // Only overlap on one byte.
                        Ꮡciphertext.ValueSlot = buff.slice(0, len(validCT));
                        copy(Ꮡciphertext.ValueSlot, validCT);
                        // Make sure it is the actual ciphertext being overlapped and not
                        // the hash digest which might be extracted/truncated in some
                        // implementations: Go one byte past the hash digest/tag and into
                        // the ciphertext.
                        nint beforeTag = len(validCT) - aeadʗ15.Overhead();
                        Ꮡdst.ValueSlot = buff.slice(beforeTag - 1, beforeTag - 1);
                        var addDataʗ5 = addData;
                        var aeadʗ17 = aeadʗ15;
                        var nonceʗ5 = nonce;
                        mustPanic(tΔ13, invalidBufferOverlapˢ, [GoFunc("TestAEAD.func4.1.2.2")] () => {
                            aeadʗ17.Open(Ꮡdst.ValueSlot, nonceʗ5, Ꮡciphertext.ValueSlot, addDataʗ5);
                        });
                    });
                });
            }
        }
    });

    var aeadʗ18 = aead;
    t.Run(appendDstˢ, [GoFunc("TestAEAD.func5")] (ж<testing.T> tΔ14) => {
        // Test all combinations of plaintext and additional data lengths.
        foreach (var (_, ptLen) in range(lengths)) {
            foreach (var (_, adLen) in range(lengths)) {
                var aeadʗ19 = aeadʗ18;
                tΔ14.Run(fmt.Sprintf("Plaintext-Length=%d,AddData-Length=%d"u8, ptLen, adLen), [GoFunc("TestAEAD.func5.1")] (ж<testing.T> tΔ15) => {
                    var aeadʗ20 = aeadʗ19;
                    tΔ15.Run(sealˢ, [GoFunc("TestAEAD.func5.1.1")] (ж<testing.T> tΔ16) => {
                        var rng = newRandReader(tΔ16);

                        var nonce = new slice<byte>(aeadʗ20.NonceSize());
                        rng.Read(nonce);

                        var shortBuff = slice<byte>("a"u8);
                        var longBuff = new slice<byte>(512);
                        rng.Read(longBuff);
                        var prefixes = slice<slice<byte>>([shortBuff, longBuff]);

                        // Check each prefix gets appended to by Seal without altering them.
                        foreach (var (_, prefix) in range(prefixes)) {
                            var (plaintext, addData) = (new slice<byte>(ptLen), new slice<byte>(adLen));
                            rng.Read(plaintext);
                            rng.Read(addData);
                            var @out = sealMsg(tΔ16, aeadʗ20, prefix, nonce, plaintext, addData);

                            // Check that Seal didn't alter the prefix
                            if (!bytes.Equal(@out.slice(0, len(prefix)), prefix)) {
                                tΔ16.Errorf("Seal alters dst instead of appending; got %s, want %s", truncateHex(@out.slice(0, len(prefix))), truncateHex(prefix));
                            }

                            if (isDeterministic(aeadʗ20)) {
                                var ciphertext = @out.slice(len(prefix));
                                // Check that the appended ciphertext wasn't affected by the prefix
                                var expectedCT = sealMsg(tΔ16, aeadʗ20, default, nonce, plaintext, addData); if (!bytes.Equal(ciphertext, expectedCT)) {
                                    tΔ16.Errorf("Seal behavior affected by pre-existing data in dst; got %s, want %s", truncateHex(ciphertext), truncateHex(expectedCT));
                                }
                            }
                        }
                    });

                    var aeadʗ21 = aeadʗ19;
                    tΔ15.Run(openˢ, [GoFunc("TestAEAD.func5.1.2")] (ж<testing.T> tΔ17) => {
                        var rng = newRandReader(tΔ17);

                        var nonce = new slice<byte>(aeadʗ21.NonceSize());
                        rng.Read(nonce);

                        var shortBuff = slice<byte>("a"u8);
                        var longBuff = new slice<byte>(512);
                        rng.Read(longBuff);
                        var prefixes = slice<slice<byte>>([shortBuff, longBuff]);

                        // Check each prefix gets appended to by Open without altering them.
                        foreach (var (_, prefix) in range(prefixes)) {
                            var (before, addData) = (new slice<byte>(adLen), new slice<byte>(ptLen));
                            rng.Read(before);
                            rng.Read(addData);
                            var ciphertext = sealMsg(tΔ17, aeadʗ21, default, nonce, before, addData);

                            var @out = openWithoutError(tΔ17, aeadʗ21, prefix, nonce, ciphertext, addData);

                            // Check that Open didn't alter the prefix
                            if (!bytes.Equal(@out.slice(0, len(prefix)), prefix)) {
                                tΔ17.Errorf("Open alters dst instead of appending; got %s, want %s", truncateHex(@out.slice(0, len(prefix))), truncateHex(prefix));
                            }

                            var after = @out.slice(len(prefix));
                            // Check that the appended plaintext wasn't affected by the prefix
                            if (!bytes.Equal(after, before)) {
                                tΔ17.Errorf("Open behavior affected by pre-existing data in dst; got %s, want %s", truncateHex(after), truncateHex(before));
                            }
                        }
                    });
                });
            }
        }
    });

    var aeadʗ22 = aead;
    t.Run(wrongNonceˢ, [GoFunc("TestAEAD.func6")] (ж<testing.T> tΔ18) => {
        if (aeadʗ22.NonceSize() == 0) {
            tΔ18.Skip(aeadDoesNotUseANonceˢ);
        }
        // Test all combinations of plaintext and additional data lengths.
        foreach (var (_, ptLen) in range(lengths)) {
            foreach (var (_, adLen) in range(lengths)) {
                var aeadʗ23 = aeadʗ22;
                tΔ18.Run(fmt.Sprintf("Plaintext-Length=%d,AddData-Length=%d"u8, ptLen, adLen), [GoFunc("TestAEAD.func6.1")] (ж<testing.T> tΔ19) => {
                    var rng = newRandReader(tΔ19);

                    var nonce = new slice<byte>(aeadʗ23.NonceSize());
                    rng.Read(nonce);

                    var (plaintext, addData) = (new slice<byte>(ptLen), new slice<byte>(adLen));
                    rng.Read(plaintext);
                    rng.Read(addData);

                    var ciphertext = sealMsg(tΔ19, aeadʗ23, default, nonce, plaintext, addData);

                    // Perturb the nonce and check for an error when Opening
                    var alterNonce = new slice<byte>(aeadʗ23.NonceSize());
                    copy(alterNonce, nonce);
                    alterNonce[len(alterNonce) - 1] += 1;
                    var (_, errΔ1) = aeadʗ23.Open(default, alterNonce, ciphertext, addData);

                    if (errΔ1 == nil) {
                        tΔ19.Errorf("Open did not error when given different nonce than Sealed with");
                    }
                });
            }
        }
    });

    var aeadʗ24 = aead;
    t.Run(wrongAddDataˢ, [GoFunc("TestAEAD.func7")] (ж<testing.T> tΔ20) => {
        // Test all combinations of plaintext and additional data lengths.
        foreach (var (_, ptLen) in range(lengths)) {
            foreach (var (_, adLen) in range(lengths)) {
                if (adLen == 0) {
                    continue;
                }

                var aeadʗ25 = aeadʗ24;
                tΔ20.Run(fmt.Sprintf("Plaintext-Length=%d,AddData-Length=%d"u8, ptLen, adLen), [GoFunc("TestAEAD.func7.1")] (ж<testing.T> tΔ21) => {
                    var rng = newRandReader(tΔ21);

                    var nonce = new slice<byte>(aeadʗ25.NonceSize());
                    rng.Read(nonce);

                    var (plaintext, addData) = (new slice<byte>(ptLen), new slice<byte>(adLen));
                    rng.Read(plaintext);
                    rng.Read(addData);

                    var ciphertext = sealMsg(tΔ21, aeadʗ25, default, nonce, plaintext, addData);

                    // Perturb the Additional Data and check for an error when Opening
                    var alterAD = new slice<byte>(adLen);
                    copy(alterAD, addData);
                    alterAD[len(alterAD) - 1] += 1;
                    var (_, errΔ2) = aeadʗ25.Open(default, nonce, ciphertext, alterAD);

                    if (errΔ2 == nil) {
                        tΔ21.Errorf("Open did not error when given different Additional Data than Sealed with");
                    }
                });
            }
        }
    });

    var aeadʗ26 = aead;
    t.Run(wrongCiphertextˢ, [GoFunc("TestAEAD.func8")] (ж<testing.T> tΔ22) => {
        // Test all combinations of plaintext and additional data lengths.
        foreach (var (_, ptLen) in range(lengths)) {
            foreach (var (_, adLen) in range(lengths)) {
                var aeadʗ27 = aeadʗ26;
                tΔ22.Run(fmt.Sprintf("Plaintext-Length=%d,AddData-Length=%d"u8, ptLen, adLen), [GoFunc("TestAEAD.func8.1")] (ж<testing.T> tΔ23) => {
                    var rng = newRandReader(tΔ23);

                    var nonce = new slice<byte>(aeadʗ27.NonceSize());
                    rng.Read(nonce);

                    var (plaintext, addData) = (new slice<byte>(ptLen), new slice<byte>(adLen));
                    rng.Read(plaintext);
                    rng.Read(addData);

                    var ciphertext = sealMsg(tΔ23, aeadʗ27, default, nonce, plaintext, addData);

                    // Perturb the ciphertext and check for an error when Opening
                    var alterCT = new slice<byte>(len(ciphertext));
                    copy(alterCT, ciphertext);
                    alterCT[len(alterCT) - 1] += 1;
                    var (_, errΔ3) = aeadʗ27.Open(default, nonce, alterCT, addData);

                    if (errΔ3 == nil) {
                        tΔ23.Errorf("Open did not error when given different ciphertext than was produced by Seal");
                    }
                });
            }
        }
    });
}

// Helper function to Seal a plaintext with additional data. Checks that
// ciphertext isn't bigger than the plaintext length plus Overhead()
internal static slice<byte> sealMsg(ж<testing.T> t, cipher.AEAD aead, slice<byte> ciphertext, slice<byte> nonce, slice<byte> plaintext, slice<byte> addData) {
    t.Helper();

    nint initialLen = len(ciphertext);

    ciphertext = aead.Seal(ciphertext, nonce, plaintext, addData);

    nint lenCT = len(ciphertext) - initialLen;

    // Appended ciphertext shouldn't ever be longer than the length of the
    // plaintext plus Overhead
    if (lenCT > len(plaintext) + aead.Overhead()) {
        t.Errorf("length of ciphertext from Seal exceeds length of plaintext by more than Overhead(); got %d, want <=%d", lenCT, len(plaintext) + aead.Overhead());
    }

    return ciphertext;
}

internal static bool isDeterministic(cipher.AEAD aead) {
    // Check if the AEAD is deterministic by checking if the same plaintext
    // encrypted with the same nonce and additional data produces the same
    // ciphertext.
    var nonce = new slice<byte>(aead.NonceSize());
    var addData = slice<byte>("additional data"u8);
    var plaintext = slice<byte>("plaintext"u8);
    var ciphertext1 = aead.Seal(default, nonce, plaintext, addData);
    var ciphertext2 = aead.Seal(default, nonce, plaintext, addData);
    return bytes.Equal(ciphertext1, ciphertext2);
}

// Helper function to Open and authenticate ciphertext. Checks that Open
// doesn't error (assuming ciphertext was well-formed with corresponding nonce
// and additional data).
internal static slice<byte> openWithoutError(ж<testing.T> t, cipher.AEAD aead, slice<byte> plaintext, slice<byte> nonce, slice<byte> ciphertext, slice<byte> addData) {
    t.Helper();

    (plaintext, var err) = aead.Open(plaintext, nonce, ciphertext, addData);
    if (err != nil) {
        t.Fatalf("Open returned error on properly formed ciphertext; got \"%s\", want \"nil\"", err);
    }

    return plaintext;
}

} // end cryptotest_package
