// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.crypto;

using bytes = bytes_package;
using hpke = go.crypto.hpke_package;
using errors = errors_package;
using fmt = fmt_package;
using strings = strings_package;
using cryptobyte = vendor.golang.org.x.crypto.cryptobyte_package;
using go.crypto;
using vendor.golang.org.x.crypto;

partial class tls_package {

public partial struct echCipher {
    public uint16 KDFID;
    public uint16 AEADID;
}

public partial struct echExtension {
    public uint16 Type;
    public slice<byte> Data;
}

partial struct echConfig {
    internal slice<byte> raw;
    public uint16 Version;
    public uint16 Length;
    public uint8 ConfigID;
    public uint16 KemID;
    public slice<byte> PublicKey;
    public slice<echCipher> SymmetricCipherSuite;
    public uint8 MaxNameLength;
    public slice<byte> PublicName;
    public slice<echExtension> Extensions;
}

internal static error errMalformedECHConfigList = errors.New("tls: malformed ECHConfigList");

partial struct echConfigErr {
    internal @string field;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string tlsMalformedECHConfigˢ => ref tlsMalformedECHConfigˢᵇ;
private static readonly @string tlsMalformedECHConfigˢᵇ = "tls: malformed ECHConfig"u8;

internal static @string Error⁔(/*this*/ ref echConfigErr e) {
    if (e.field == ""u8) {
        return tlsMalformedECHConfigˢ;
    }
    return fmt.Sprintf("tls: malformed ECHConfig, invalid %s field"u8, e.field);
}

internal static (bool skip, echConfig ec, error err) parseECHConfig(slice<byte> enc) {
    ref var ec = ref heap(new echConfig(), out var Ꮡec);

    ref var s = ref heap<cryptobyte.String>((cryptobyte.String)enc, out var Ꮡs);
    ec.raw = (slice<byte>)enc;
    if (!s.ReadUint16(Ꮡec.ᏑVersion)) {
        (bool ᴛ1, ec, error ᴛ2) = (false, new echConfig(), new echConfigErrжerror(Ꮡ(new echConfigErr("version")))); return (ᴛ1, ec, ᴛ2);
    }
    if (!s.ReadUint16(Ꮡec.ᏑLength)) {
        (bool ᴛ3, ec, error ᴛ4) = (false, new echConfig(), new echConfigErrжerror(Ꮡ(new echConfigErr("length")))); return (ᴛ3, ec, ᴛ4);
    }
    if (len(ec.raw) < (nint)ec.Length + 4) {
        (bool ᴛ5, ec, error ᴛ6) = (false, new echConfig(), new echConfigErrжerror(Ꮡ(new echConfigErr("length")))); return (ᴛ5, ec, ᴛ6);
    }
    ec.raw = ec.raw.slice(0, (uint16)(ec.Length + 4));
    if (ec.Version != extensionEncryptedClientHello) {
        s.Skip((nint)ec.Length);
        return (true, ec = new echConfig(), default);
    }
    if (!s.ReadUint8(Ꮡec.ᏑConfigID)) {
        (bool ᴛ7, ec, error ᴛ8) = (false, new echConfig(), new echConfigErrжerror(Ꮡ(new echConfigErr("config_id")))); return (ᴛ7, ec, ᴛ8);
    }
    if (!s.ReadUint16(Ꮡec.ᏑKemID)) {
        (bool ᴛ9, ec, error ᴛ10) = (false, new echConfig(), new echConfigErrжerror(Ꮡ(new echConfigErr("kem_id")))); return (ᴛ9, ec, ᴛ10);
    }
    if (!readUint16LengthPrefixed(Ꮡs, Ꮡec.ᏑPublicKey)) {
        (bool ᴛ11, ec, error ᴛ12) = (false, new echConfig(), new echConfigErrжerror(Ꮡ(new echConfigErr("public_key")))); return (ᴛ11, ec, ᴛ12);
    }
    ref var cipherSuites = ref heap<cryptobyte.String>(out var ᏑcipherSuites);
    if (!s.ReadUint16LengthPrefixed(ᏑcipherSuites)) {
        (bool ᴛ13, ec, error ᴛ14) = (false, new echConfig(), new echConfigErrжerror(Ꮡ(new echConfigErr("cipher_suites")))); return (ᴛ13, ec, ᴛ14);
    }
    while (!cipherSuites.Empty()) {
        ref var c = ref heap(new echCipher(), out var Ꮡc);
        if (!cipherSuites.ReadUint16(Ꮡc.ᏑKDFID)) {
            (bool ᴛ15, ec, error ᴛ16) = (false, new echConfig(), new echConfigErrжerror(Ꮡ(new echConfigErr("cipher_suites kdf_id")))); return (ᴛ15, ec, ᴛ16);
        }
        if (!cipherSuites.ReadUint16(Ꮡc.ᏑAEADID)) {
            (bool ᴛ17, ec, error ᴛ18) = (false, new echConfig(), new echConfigErrжerror(Ꮡ(new echConfigErr("cipher_suites aead_id")))); return (ᴛ17, ec, ᴛ18);
        }
        ec.SymmetricCipherSuite = append(ec.SymmetricCipherSuite, c);
    }
    if (!s.ReadUint8(Ꮡec.ᏑMaxNameLength)) {
        (bool ᴛ19, ec, error ᴛ20) = (false, new echConfig(), new echConfigErrжerror(Ꮡ(new echConfigErr("maximum_name_length")))); return (ᴛ19, ec, ᴛ20);
    }
    ref var publicName = ref heap<cryptobyte.String>(out var ᏑpublicName);
    if (!s.ReadUint8LengthPrefixed(ᏑpublicName)) {
        (bool ᴛ21, ec, error ᴛ22) = (false, new echConfig(), new echConfigErrжerror(Ꮡ(new echConfigErr("public_name")))); return (ᴛ21, ec, ᴛ22);
    }
    ec.PublicName = publicName;
    ref var extensions = ref heap<cryptobyte.String>(out var Ꮡextensions);
    if (!s.ReadUint16LengthPrefixed(Ꮡextensions)) {
        (bool ᴛ23, ec, error ᴛ24) = (false, new echConfig(), new echConfigErrжerror(Ꮡ(new echConfigErr("extensions")))); return (ᴛ23, ec, ᴛ24);
    }
    while (!extensions.Empty()) {
        ref var e = ref heap(new echExtension(), out var Ꮡe);
        if (!extensions.ReadUint16(Ꮡe.ᏑType)) {
            (bool ᴛ25, ec, error ᴛ26) = (false, new echConfig(), new echConfigErrжerror(Ꮡ(new echConfigErr("extensions type")))); return (ᴛ25, ec, ᴛ26);
        }
        if (!extensions.ReadUint16LengthPrefixed(Ꮡe.ᏑData.Reinterpret<slice<byte>, cryptobyte.String>())) {
            (bool ᴛ27, ec, error ᴛ28) = (false, new echConfig(), new echConfigErrжerror(Ꮡ(new echConfigErr("extensions data")))); return (ᴛ27, ec, ᴛ28);
        }
        ec.Extensions = append(ec.Extensions, e);
    }

    return (false, ec, default);
}

// parseECHConfigList parses a draft-ietf-tls-esni-18 ECHConfigList, returning a
// slice of parsed ECHConfigs, in the same order they were parsed, or an error
// if the list is malformed.
internal static (slice<echConfig>, error) parseECHConfigList(slice<byte> data) {
    var s = (cryptobyte.String)data;
    ref var length = ref heap(new uint16(), out var Ꮡlength);
    if (!s.ReadUint16(Ꮡlength)) {
        return (default, errMalformedECHConfigList);
    }
    if (length != (uint16)(len(data) - 2)) {
        return (default, errMalformedECHConfigList);
    }
    slice<echConfig> configs = default;
    while (len(s) > 0) {
        if (len(s) < 4) {
            return (default, errors.New(tlsMalformedECHConfigˢ));
        }
        var configLen = (uint16)((uint16)((uint16)s[2] << 8) | (uint16)s[3]);
        var (skip, ec, err) = parseECHConfig(s);
        if (err != nil) {
            return (default, err);
        }
        s = s.slice((uint16)(configLen + 4));
        if (!skip) {
            configs = append(configs, ec);
        }
    }
    return (configs, default);
}

internal static (ж<echConfig>, hpke.PublicKey, hpke.KDF, hpke.AEAD) pickECHConfig(slice<echConfig> list) {
    foreach (var (_, vᴛ1) in range(list)) {
        ref var ec = ref heap(new echConfig(), out var Ꮡec);
        ec = vᴛ1;

        if (!validDNSName((@string)ec.PublicName)) {
            continue;
        }
        bool unsupportedExt = default;
        foreach (var (_, ext) in range(ec.Extensions)) {
            // If high order bit is set to 1 the extension is mandatory.
            // Since we don't support any extensions, if we see a mandatory
            // bit, we skip the config.
            if ((uint16)(ext.Type & (uint16)((uint16)(1 << 15))) != 0) {
                unsupportedExt = true;
            }
        }
        if (unsupportedExt) {
            continue;
        }
        if (!kexPolicyAllowsKEM(ec.KemID)) {
            continue;
        }
        var (kem, err) = hpke.NewKEM(ec.KemID);
        if (err != nil) {
            continue;
        }
        (var pub, err) = kem.NewPublicKey(ec.PublicKey);
        if (err != nil) {
            // This is an error in the config, but killing the connection feels
            // excessive.
            continue;
        }
        foreach (var (_, cs) in range(ec.SymmetricCipherSuite)) {
            // All of the supported AEADs and KDFs are fine, rather than
            // imposing some sort of preference here, we just pick the first
            // valid suite.
            var (kdf, errΔ1) = hpke.NewKDF(cs.KDFID);
            if (errΔ1 != nil) {
                continue;
            }
            (var aead, errΔ1) = hpke.NewAEAD(cs.AEADID);
            if (errΔ1 != nil) {
                continue;
            }
            return (Ꮡec, pub, kdf, aead);
        }
    }
    return (default, default, default, default);
}

internal static (slice<byte>, error) encodeInnerClientHello(ж<clientHelloMsg> Ꮡinner, nint maxNameLength) {
    ref var inner = ref Ꮡinner.DerefOrNull();

    var (h, err) = Ꮡinner.marshalMsg(true);
    if (err != nil) {
        return (default, err);
    }
    h = h[4..]; // strip four byte prefix

    nint paddingLen = default;
    if (inner.serverName != ""u8) {
        paddingLen = max(0, maxNameLength - len(inner.serverName));
    } else {
        paddingLen = maxNameLength + 9;
    }
    paddingLen = 31 - ((len(h) + paddingLen - 1) % 32);

    return (appendꓸꓸꓸ(h, makeꓸꓸꓸ<byte>(paddingLen)), default);
}

internal static bool skipUint8LengthPrefixed(ж<cryptobyte.String> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    ref var skip = ref heap(new uint8(), out var Ꮡskip);
    if (!s.ReadUint8(Ꮡskip)) {
        return false;
    }
    return s.Skip((nint)skip);
}

internal static bool skipUint16LengthPrefixed(ж<cryptobyte.String> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    ref var skip = ref heap(new uint16(), out var Ꮡskip);
    if (!s.ReadUint16(Ꮡskip)) {
        return false;
    }
    return s.Skip((nint)skip);
}

partial struct rawExtension {
    internal uint16 extType;
    internal slice<byte> data;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string tlsMalformedOuterClientˢ => ref tlsMalformedOuterClientˢᵇ;
private static readonly @string tlsMalformedOuterClientˢᵇ = "tls: malformed outer client hello"u8;
internal static ref readonly @string tlsInvalidInnerClientˢ => ref tlsInvalidInnerClientˢᵇ;
private static readonly @string tlsInvalidInnerClientˢᵇ = "tls: invalid inner client hello"u8;

internal static (slice<rawExtension>, error) extractRawExtensions(ref clientHelloMsg hello) {
    var rawExtensionsᴷ = new stackAppend<rawExtension>(moves: true);

    ref var s = ref heap<cryptobyte.String>((cryptobyte.String)hello.original, out var Ꮡs);
    if (!s.Skip(4 + 2 + 32) || // header, version, random
        !skipUint8LengthPrefixed(Ꮡs) || // session ID
        !skipUint16LengthPrefixed(Ꮡs) || // cipher suites
        !skipUint8LengthPrefixed(Ꮡs)) { // compression methods
        return (default, errors.New(tlsMalformedOuterClientˢ));
    }
    slice<rawExtension> rawExtensions = default;
    ref var extensions = ref heap<cryptobyte.String>(out var Ꮡextensions);
    if (!s.ReadUint16LengthPrefixed(Ꮡextensions)) {
        return (default, errors.New(tlsMalformedOuterClientˢ));
    }

    while (!extensions.Empty()) {
        ref var extension = ref heap(new uint16(), out var Ꮡextension);
        ref var extData = ref heap<cryptobyte.String>(out var ᏑextData);
        if (!extensions.ReadUint16(Ꮡextension) || !extensions.ReadUint16LengthPrefixed(ᏑextData)) {
            return (default, errors.New(tlsInvalidInnerClientˢ));
        }
        rawExtensions = append(rawExtensionsᴷ, rawExtensions, new rawExtension(extension, extData));
    }
    rawExtensions = builtin.move2heap(rawExtensionsᴷ, rawExtensions);
    return (rawExtensions, default);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string tlsInvalidOuterˢ => ref tlsInvalidOuterˢᵇ;
private static readonly @string tlsInvalidOuterˢᵇ = "tls: invalid outer extensions"u8;
internal static ref readonly @string tlsInvalidReconstructedˢ => ref tlsInvalidReconstructedˢᵇ;
private static readonly @string tlsInvalidReconstructedˢᵇ = "tls: invalid reconstructed inner client hello"u8;
internal static ref readonly @string tlsClientSentEncryptedˢ => ref tlsClientSentEncryptedˢᵇ;
private static readonly @string tlsClientSentEncryptedˢᵇ = "tls: client sent encrypted_client_hello extension with unsupported versions"u8;
internal static ref readonly @string tlsClientSentEncryptedˢ2 => ref tlsClientSentEncryptedˢ2ᵇ;
private static readonly @string tlsClientSentEncryptedˢ2ᵇ = "tls: client sent encrypted_client_hello extension but did not offer TLS 1.3"u8;

internal static (ж<clientHelloMsg>, error) decodeInnerClientHello(ж<clientHelloMsg> outer, slice<byte> encoded) {
    // Reconstructing the inner client hello from its encoded form is somewhat
    // complicated. It is missing its header (message type and length), session
    // ID, and the extensions may be compressed. Since we need to put the
    // extensions back in the same order as they were in the raw outer hello,
    // and since we don't store the raw extensions, or the order we parsed them
    // in, we need to reparse the raw extensions from the outer hello in order
    // to properly insert them into the inner hello. This _should_ result in raw
    // bytes which match the hello as it was generated by the client.
    ref var innerReader = ref heap<cryptobyte.String>((cryptobyte.String)encoded, out var ᏑinnerReader);
    ref var versionAndRandom = ref heap<slice<byte>>(out var ᏑversionAndRandom);
    ref var sessionID = ref heap<slice<byte>>(out var ᏑsessionID);
    ref var cipherSuites = ref heap<slice<byte>>(out var ᏑcipherSuites);
    ref var compressionMethods = ref heap<slice<byte>>(out var ᏑcompressionMethods);
    ref var extensions = ref heap<cryptobyte.String>(out var Ꮡextensions);
    if (!innerReader.ReadBytes(ᏑversionAndRandom, 2 + 32) || !readUint8LengthPrefixed(ᏑinnerReader, ᏑsessionID) || len(sessionID) != 0 || !readUint16LengthPrefixed(ᏑinnerReader, ᏑcipherSuites) || !readUint8LengthPrefixed(ᏑinnerReader, ᏑcompressionMethods) || !innerReader.ReadUint16LengthPrefixed(Ꮡextensions)) {
        return (default, errors.New(tlsInvalidInnerClientˢ));
    }

    // The specification says we must verify that the trailing padding is all
    // zeros. This is kind of weird for TLS messages, where we generally just
    // throw away any trailing garbage.
    foreach (var (_, p) in range<byte>(innerReader)) {
        if (p != 0) {
            return (default, errors.New(tlsInvalidInnerClientˢ));
        }
    }

    var (rawOuterExts, err) = extractRawExtensions(ref (outer).DerefOrNull());
    if (err != nil) {
        return (default, err);
    }

    var recon = cryptobyte.NewBuilder(default);
    recon.AddUint8(typeClientHello);
    var rawOuterExtsʗ1 = rawOuterExts;
    recon.AddUint24LengthPrefixed([GoFunc("decodeInnerClientHello.func1")] (ж<cryptobyte.Builder> reconΔ1) => {
        reconΔ1.AddBytes(ᏑversionAndRandom.ValueSlot);
        reconΔ1.AddUint8LengthPrefixed([GoFunc("decodeInnerClientHello.func1.1")] (ж<cryptobyte.Builder> reconΔ2) => {
            reconΔ2.AddBytes(outer.Value.sessionId);
        });
        reconΔ1.AddUint16LengthPrefixed([GoFunc("decodeInnerClientHello.func1.2")] (ж<cryptobyte.Builder> reconΔ3) => {
            reconΔ3.AddBytes(ᏑcipherSuites.ValueSlot);
        });
        reconΔ1.AddUint8LengthPrefixed([GoFunc("decodeInnerClientHello.func1.3")] (ж<cryptobyte.Builder> reconΔ4) => {
            reconΔ4.AddBytes(ᏑcompressionMethods.ValueSlot);
        });
        var rawOuterExtsʗ2 = rawOuterExtsʗ1;
        reconΔ1.AddUint16LengthPrefixed([GoFunc("decodeInnerClientHello.func1.4")] (ж<cryptobyte.Builder> reconΔ5) => {
            bool outerExtensionsSeen = default;
            while (!Ꮡextensions.ValueSlot.Empty()) {
                ref var extension = ref heap(new uint16(), out var Ꮡextension);
                ref var extData = ref heap<cryptobyte.String>(out var ᏑextData);
                if (!Ꮡextensions.ValueSlot.ReadUint16(Ꮡextension) || !Ꮡextensions.ValueSlot.ReadUint16LengthPrefixed(ᏑextData)) {
                    reconΔ5.SetError(errors.New(tlsInvalidInnerClientˢ));
                    return;
                }
                if (extension == extensionECHOuterExtensions) {
                    if (outerExtensionsSeen) {
                        reconΔ5.SetError(errors.New(tlsInvalidOuterˢ));
                        return;
                    }
                    outerExtensionsSeen = true;
                    ref var outerExtensions = ref heap<cryptobyte.String>(out var ᏑouterExtensions);
                    if (!ᏑextData.ValueSlot.ReadUint8LengthPrefixed(ᏑouterExtensions) || !ᏑextData.ValueSlot.Empty() || outerExtensions.Empty()) {
                        reconΔ5.SetError(errors.New(tlsInvalidInnerClientˢ));
                        return;
                    }
                    // OuterExtensions reconstruction per RFC 9849, Appendix A.
                    // i scans the outer extensions in order and never rewinds,
                    // so a referenced type that is out of order or duplicated
                    // cannot be found again and is rejected.
                    nint i = default;
                    while (!outerExtensions.Empty()) {
                        ref var extType = ref heap(new uint16(), out var ᏑextType);
                        if (!outerExtensions.ReadUint16(ᏑextType)) {
                            reconΔ5.SetError(errors.New(tlsInvalidInnerClientˢ));
                            return;
                        }
                        if (extType == extensionEncryptedClientHello || extType == extensionECHOuterExtensions) {
                            reconΔ5.SetError(errors.New(tlsInvalidOuterˢ));
                            return;
                        }
                        for (; i <= len(rawOuterExtsʗ2); i++) {
                            if (i == len(rawOuterExtsʗ2)) {
                                reconΔ5.SetError(errors.New(tlsInvalidOuterˢ));
                                return;
                            }
                            if (rawOuterExtsʗ2[i].extType == extType) {
                                break;
                            }
                        }
                        reconΔ5.AddUint16(rawOuterExtsʗ2[i].extType);
                        var rawOuterExtsʗ3 = rawOuterExtsʗ2;
                        reconΔ5.AddUint16LengthPrefixed([GoFunc("decodeInnerClientHello.func1.4.1")] (ж<cryptobyte.Builder> reconΔ6) => {
                            reconΔ6.AddBytes(rawOuterExtsʗ3[i].data);
                        });
                        i++;
                    }
                } else {
                    reconΔ5.AddUint16(extension);
                    reconΔ5.AddUint16LengthPrefixed([GoFunc("decodeInnerClientHello.func1.4.2")] (ж<cryptobyte.Builder> reconΔ7) => {
                        reconΔ7.AddBytes(ᏑextData.ValueSlot);
                    });
                }
            }
        });
    });

    (var reconBytes, err) = recon.Bytes();
    if (err != nil) {
        return (default, err);
    }
    var inner = Ꮡ(new clientHelloMsg());
    if (!inner.unmarshal(reconBytes)) {
        return (default, errors.New(tlsInvalidReconstructedˢ));
    }

    if (!bytes.Equal(inner.encryptedClientHello, [(uint8)innerECHExt])) {
        return (default, errInvalidECHExt);
    }

    var hasTLS13 = false;
    foreach (var (_, v) in range(inner.supportedVersions)) {
        // Skip GREASE values (values of the form 0x?A0A).
        // GREASE (Generate Random Extensions And Sustain Extensibility) is a mechanism used by
        // browsers like Chrome to ensure TLS implementations correctly ignore unknown values.
        // GREASE values follow a specific pattern: 0x?A0A, where ? can be any hex digit.
        // These values should be ignored when processing supported TLS versions.
        if ((uint16)(v & 0x0F0F) == 0x0A0A && (uint16)(v & 0xff) == (uint16)((v >> 8))) {
            continue;
        }

        // Ensure at least TLS 1.3 is offered.
        if (v == VersionTLS13) {
            hasTLS13 = true;
        } else if (v < VersionTLS13) {
            // Reject if any non-GREASE value is below TLS 1.3, as ECH requires TLS 1.3+.
            return (default, errors.New(tlsClientSentEncryptedˢ));
        }
    }

    if (!hasTLS13) {
        return (default, errors.New(tlsClientSentEncryptedˢ2));
    }

    return (inner, default);
}

internal static (slice<byte>, error) decryptECHPayload(ж<hpke.Recipient> Ꮡcontext, slice<byte> hello, slice<byte> payload) {
    ref var context = ref Ꮡcontext.DerefOrNull();

    var outerAAD = bytes.Replace(hello[4..], payload, new slice<byte>(len(payload)), 1);
    return context.Open(outerAAD, payload);
}

internal static (slice<byte>, error) generateOuterECHExt(uint8 id, uint16 kdfID, uint16 aeadID, slice<byte> encodedKey, slice<byte> payload) {
    ref var b = ref heap(new cryptobyte.Builder(), out var Ꮡb);
    b.AddUint8(0); // outer
    b.AddUint16(kdfID);
    b.AddUint16(aeadID);
    b.AddUint8(id);
    var encodedKeyʗ1 = encodedKey;
    Ꮡb.AddUint16LengthPrefixed([GoFunc("generateOuterECHExt.func1")] (ж<cryptobyte.Builder> bΔ1) => {
        bΔ1.AddBytes(encodedKeyʗ1);
    });
    var payloadʗ1 = payload;
    Ꮡb.AddUint16LengthPrefixed([GoFunc("generateOuterECHExt.func2")] (ж<cryptobyte.Builder> bΔ2) => {
        bΔ2.AddBytes(payloadʗ1);
    });
    return b.Bytes();
}

internal static error computeAndUpdateOuterECHExtension(ж<clientHelloMsg> Ꮡouter, ж<clientHelloMsg> inner, ref echClientContext ech, bool useKey) {
    ref var outer = ref Ꮡouter.DerefOrNull();

    slice<byte> encapKey = default;
    if (useKey) {
        encapKey = ech.encapsulatedKey;
    }
    var (encodedInner, err) = encodeInnerClientHello(inner, (nint)ech.config.MaxNameLength);
    if (err != nil) {
        return err;
    }
    // NOTE: the tag lengths for all of the supported AEADs are the same (16
    // bytes), so we have hardcoded it here. If we add support for another AEAD
    // with a different tag length, we will need to change this.
    nint encryptedLen = len(encodedInner) + 16; // AEAD tag length
    (outer.encryptedClientHello, err) = generateOuterECHExt(ech.config.ConfigID, ech.kdfID, ech.aeadID, encapKey, new slice<byte>(encryptedLen));
    if (err != nil) {
        return err;
    }
    (var serializedOuter, err) = Ꮡouter.marshal();
    if (err != nil) {
        return err;
    }
    serializedOuter = serializedOuter[4..]; // strip the four byte prefix
    (var encryptedInner, err) = ech.hpkeContext.Seal(serializedOuter, encodedInner);
    if (err != nil) {
        return err;
    }
    (outer.encryptedClientHello, err) = generateOuterECHExt(ech.config.ConfigID, ech.kdfID, ech.aeadID, encapKey, encryptedInner);
    if (err != nil) {
        return err;
    }
    return default;
}

// validDNSName is a rather rudimentary check for the validity of a DNS name.
// This is used to check if the public_name in a ECHConfig is valid when we are
// picking a config. This can be somewhat lax because even if we pick a
// valid-looking name, the DNS layer will later reject it anyway.
internal static bool validDNSName(@string name) {
    if (len(name) > 253) {
        return false;
    }
    var labels = strings.Split(name, ".");
    if (len(labels) <= 1) {
        return false;
    }
    foreach (var (_, l) in range(labels)) {
        nint labelLen = len(l);
        if (labelLen == 0) {
            return false;
        }
        foreach (var (i, r) in l) {
            if (r == '-' && (i == 0 || i == labelLen - 1)) {
                return false;
            }
            if ((r < '0' || r > '9') && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && r != '-') {
                return false;
            }
        }
    }
    return true;
}

// ECHRejectionError is the error type returned when ECH is rejected by a remote
// server. If the server offered a ECHConfigList to use for retries, the
// RetryConfigList field will contain this list.
//
// The client may treat an ECHRejectionError with an empty set of RetryConfigs
// as a secure signal from the server.
partial struct ECHRejectionError {
    public slice<byte> RetryConfigList;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string tlsServerRejectedEchˢ => ref tlsServerRejectedEchˢᵇ;
private static readonly @string tlsServerRejectedEchˢᵇ = "tls: server rejected ECH"u8;

internal static @string Error⁔(/*this*/ ref ECHRejectionError e) {
    return tlsServerRejectedEchˢ;
}

internal static error errMalformedECHExt = errors.New("tls: malformed encrypted_client_hello extension");
internal static error errInvalidECHExt = errors.New("tls: client sent invalid encrypted_client_hello extension");

partial struct echExtType /*num:uint8*/;

internal static echExtType innerECHExt => 1;
internal static echExtType outerECHExt => 0;

internal static (echExtType echType, echCipher cs, uint8 configID, slice<byte> encap, slice<byte> payload, error err) parseECHExt(slice<byte> ext) {
    echExtType echType = default;
    ref var cs = ref heap(new echCipher(), out var Ꮡcs);
    ref var configID = ref heap(new uint8(), out var ᏑconfigID);
    ref var encap = ref heap<slice<byte>>(out var Ꮡencap);
    ref var payload = ref heap<slice<byte>>(out var Ꮡpayload);
    error err = default;

    var data = new slice<byte>(len(ext));
    copy(data, ext);
    ref var s = ref heap<cryptobyte.String>((cryptobyte.String)data, out var Ꮡs);
    ref var echInt = ref heap(new uint8(), out var ᏑechInt);
    if (!s.ReadUint8(ᏑechInt)) {
        err = errMalformedECHExt;
        return (echType, cs, configID, encap, payload, err);
    }
    echType = (echExtType)echInt;
    if (echType == innerECHExt) {
        if (!s.Empty()) {
            err = errMalformedECHExt;
            return (echType, cs, configID, encap, payload, err);
        }
        return (echType, cs, configID = 0, encap = default, payload = default, default);
    }
    if (echType != outerECHExt) {
        err = errInvalidECHExt;
        return (echType, cs, configID, encap, payload, err);
    }
    if (!s.ReadUint16(Ꮡcs.ᏑKDFID)) {
        err = errMalformedECHExt;
        return (echType, cs, configID, encap, payload, err);
    }
    if (!s.ReadUint16(Ꮡcs.ᏑAEADID)) {
        err = errMalformedECHExt;
        return (echType, cs, configID, encap, payload, err);
    }
    if (!s.ReadUint8(ᏑconfigID)) {
        err = errMalformedECHExt;
        return (echType, cs, configID, encap, payload, err);
    }
    if (!readUint16LengthPrefixed(Ꮡs, Ꮡencap)) {
        err = errMalformedECHExt;
        return (echType, cs, configID, encap, payload, err);
    }
    if (!readUint16LengthPrefixed(Ꮡs, Ꮡpayload)) {
        err = errMalformedECHExt;
        return (echType, cs, configID, encap, payload, err);
    }

    // NOTE: clone encap and payload so that mutating them does not mutate the
    // raw extension bytes.
    var evalᴛ1 = bytes.Clone(encap);
    var evalᴛ2 = bytes.Clone(payload);
    (echExtType ᴛ29, echCipher ᴛ30, uint8 ᴛ31, encap, payload, error ᴛ32) = (echType, cs, configID, evalᴛ1, evalᴛ2, default); return (ᴛ29, ᴛ30, ᴛ31, encap, payload, ᴛ32);
}

internal static (ж<clientHelloMsg>, ж<echServerContext>, error) processECHClientHello⁔(/*this*/ ж<Conn> Ꮡc, ж<clientHelloMsg> Ꮡouter, slice<EncryptedClientHelloKey> echKeys) {
    ref var c = ref Ꮡc.DerefOrNull();
    ref var outer = ref Ꮡouter.DerefOrNull();

    ref var echCiphersuite = ref heap<echCipher>(out var ᏑechCiphersuite);
    ref var configID = ref heap<uint8>(out var ᏑconfigID);
    (var echType, echCiphersuite, configID, var encap, var payload, var err) = parseECHExt(outer.encryptedClientHello);
    if (err != nil) {
        if (errors.Is(err, errInvalidECHExt)) {
            Ꮡc.sendAlert(alertIllegalParameter);
        } else {
            Ꮡc.sendAlert(alertDecodeError);
        }

        return (default, default, errInvalidECHExt);
    }

    if (echType == innerECHExt) {
        return (Ꮡouter, Ꮡ(new echServerContext(inner: true)), default);
    }

    if (len(echKeys) == 0) {
        return (Ꮡouter, default, default);
    }

    foreach (var (_, echKey) in range(echKeys)) {
        var (skip, config, errΔ1) = parseECHConfig(echKey.Config);
        if (errΔ1 != nil || skip) {
            Ꮡc.sendAlert(alertInternalError);
            return (default, default, fmt.Errorf("tls: invalid EncryptedClientHelloKey Config: %s"u8, errΔ1));
        }
        if (skip) {
            continue;
        }
        // Don't decrypt with keys disallowed by the tlskex GODEBUG setting,
        // rejecting ECH if the client used one of them.
        if (!kexPolicyAllowsKEM(config.KemID)) {
            continue;
        }
        (var kem, errΔ1) = hpke.NewKEM(config.KemID);
        if (errΔ1 != nil) {
            Ꮡc.sendAlert(alertInternalError);
            return (default, default, fmt.Errorf("tls: invalid EncryptedClientHelloKey Config KEM: %s"u8, errΔ1));
        }
        (var echPriv, errΔ1) = kem.NewPrivateKey(echKey.PrivateKey);
        if (errΔ1 != nil) {
            Ꮡc.sendAlert(alertInternalError);
            return (default, default, fmt.Errorf("tls: invalid EncryptedClientHelloKey PrivateKey: %s"u8, errΔ1));
        }
        (var kdf, errΔ1) = hpke.NewKDF(echCiphersuite.KDFID);
        if (errΔ1 != nil) {
            Ꮡc.sendAlert(alertInternalError);
            return (default, default, fmt.Errorf("tls: invalid EncryptedClientHelloKey Config KDF: %s"u8, errΔ1));
        }
        (var aead, errΔ1) = hpke.NewAEAD(echCiphersuite.AEADID);
        if (errΔ1 != nil) {
            Ꮡc.sendAlert(alertInternalError);
            return (default, default, fmt.Errorf("tls: invalid EncryptedClientHelloKey Config AEAD: %s"u8, errΔ1));
        }
        var info = appendꓸꓸꓸ(slice<byte>("tls ech\x00"u8), echKey.Config);
        (var hpkeContext, errΔ1) = hpke.NewRecipient(encap, echPriv, kdf, aead, info);
        if (errΔ1 != nil) {
            // attempt next trial decryption
            continue;
        }

        (var encodedInner, errΔ1) = decryptECHPayload(hpkeContext, outer.original, payload);
        if (errΔ1 != nil) {
            // attempt next trial decryption
            continue;
        }

        // NOTE: we do not enforce that the sent server_name matches the ECH
        // configs PublicName, since this is not particularly important, and
        // the client already had to know what it was in order to properly
        // encrypt the payload. This is only a MAY in the spec, so we're not
        // doing anything revolutionary.

        (var echInner, errΔ1) = decodeInnerClientHello(Ꮡouter, encodedInner);
        if (errΔ1 != nil) {
            Ꮡc.sendAlert(alertIllegalParameter);
            return (default, default, errInvalidECHExt);
        }

        c.echAccepted = true;

        return (echInner, Ꮡ(new echServerContext(
            hpkeContext: hpkeContext,
            configID: configID,
            ciphersuite: echCiphersuite
        )), default);
    }

    return (Ꮡouter, default, default);
}

internal static (slice<byte>, error) buildRetryConfigList(slice<EncryptedClientHelloKey> keys) {
    bool atLeastOneRetryConfig = default;
    ref var retryBuilder = ref heap(new cryptobyte.Builder(), out var ᏑretryBuilder);
    var keysʗ1 = keys;
    ᏑretryBuilder.AddUint16LengthPrefixed([GoFunc("buildRetryConfigList.func1")] (ж<cryptobyte.Builder> b) => {
        foreach (var (_, c) in range(keysʗ1)) {
            if (!c.SendAsRetry) {
                continue;
            }
            if (kexPolicy != "all"u8) {
                // Don't advertise configs with a KEM disallowed by the tlskex
                // GODEBUG setting, or that can't be parsed to tell.
                var (skip, config, err) = parseECHConfig(c.Config);
                if (err != nil || !skip && !kexPolicyAllowsKEM(config.KemID)) {
                    continue;
                }
            }
            atLeastOneRetryConfig = true;
            b.AddBytes(c.Config);
        }
    });
    if (!atLeastOneRetryConfig) {
        return (default, default);
    }
    return retryBuilder.Bytes();
}

} // end tls_package
