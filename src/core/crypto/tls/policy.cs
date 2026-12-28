// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.crypto;

using crypto = crypto_package;
using ecdsa = go.crypto.ecdsa_package;
using elliptic = go.crypto.elliptic_package;
using rsa = go.crypto.rsa_package;
using Δx509 = go.crypto.x509_package;
using fmt = fmt_package;
using godebug = go.@internal.godebug_package;
using go.@internal;
using go.crypto;

partial class tls_package {

// tlskex and tlsauth restrict the key exchanges and the authentication
// algorithms that can be negotiated, regardless of the Config.
internal static @string kexPolicy = policySetting("tlskex", "all");
internal static @string authPolicy = policySetting("tlsauth", "all");

internal static @string policySetting(@string name, @string defaultValue) {
    @string v = godebug.New(name).Value();
    switch (ᐧ) {
    case {} when v == ""u8: {
        return defaultValue;
    }
    case {} when v == "all"u8 || v == "no256ecc"u8: {
        return v;
    }
    case {} when v == "pq"u8: {
        // ML-DSA is not available in Go 1.26, so nothing could satisfy
        // tlsauth=pq.
        if (name == "tlsauth"u8) {
            throw panic("crypto/tls: GODEBUG setting tlsauth=pq requires ML-DSA, which is not available in Go 1.26");
        }
        return v;
    }
    default: {
        throw panic("crypto/tls: unknown GODEBUG setting " + name + "=" + v);
        break;
    }}
}

// kexPolicyAllowsCurve reports whether the tlskex GODEBUG setting allows the
// key exchange c.
internal static bool kexPolicyAllowsCurve(CurveID c) {
    var kexPolicyᴛ1 = kexPolicy;
    switch (ᐧ) {
    case {} when kexPolicyᴛ1 == "all"u8: {
        return true;
    }
    case {} when kexPolicyᴛ1 == "no256ecc"u8: {
        switch (c) {
        case var ᴛ when ᴛ == CurveP384 || ᴛ == CurveP521 || ᴛ == X25519MLKEM768 || ᴛ == SecP256r1MLKEM768 || ᴛ == SecP384r1MLKEM1024: {
            return true;
        }}
        return false;
    }
    case {} when kexPolicyᴛ1 == "pq"u8: {
        switch (c) {
        case var ᴛ when ᴛ == X25519MLKEM768 || ᴛ == SecP256r1MLKEM768 || ᴛ == SecP384r1MLKEM1024: {
            return true;
        }}
        return false;
    }
    default: {
        throw panic("tls: internal error: unknown tlskex policy");
        break;
    }}
}

// kexPolicyAllowsKEM reports whether the tlskex GODEBUG setting allows the HPKE
// KEM with the given ID to be used for Encrypted Client Hello.
internal static bool kexPolicyAllowsKEM(uint16 id) {
    var kexPolicyᴛ1 = kexPolicy;
    switch (ᐧ) {
    case {} when kexPolicyᴛ1 == "all"u8: {
        return true;
    }
    case {} when kexPolicyᴛ1 == "no256ecc"u8: {
        switch (id) {
        case 0x0011 or 0x0012 or 0x0041 or 0x0042 or 0x0050 or 0x0051 or 0x647a: { // MLKEM768-X25519
            // DHKEM(P-384, HKDF-SHA384)
            // DHKEM(P-521, HKDF-SHA512)
            // ML-KEM-768
            // ML-KEM-1024
            // MLKEM768-P256
            // MLKEM1024-P384
            return true;
        }}
        return false;
    }
    case {} when kexPolicyᴛ1 == "pq"u8: {
        switch (id) {
        case 0x0041 or 0x0042 or 0x0050 or 0x0051 or 0x647a: { // MLKEM768-X25519
            // ML-KEM-768
            // ML-KEM-1024
            // MLKEM768-P256
            // MLKEM1024-P384
            return true;
        }}
        return false;
    }
    default: {
        throw panic("tls: internal error: unknown tlskex policy");
        break;
    }}
}

// authPolicyAllowsSignatureAlgorithm reports whether the tlsauth GODEBUG
// setting allows the signature algorithm s at the given protocol version.
internal static bool authPolicyAllowsSignatureAlgorithm(uint16 version, SignatureScheme s) {
    var authPolicyᴛ1 = authPolicy;
    switch (ᐧ) {
    case {} when authPolicyᴛ1 == "all"u8: {
        return true;
    }
    case {} when authPolicyᴛ1 == "no256ecc"u8: {
        switch (s) {
        case var ᴛ when ᴛ == PSSWithSHA256 || ᴛ == PSSWithSHA384 || ᴛ == PSSWithSHA512 || ᴛ == PKCS1WithSHA256 || ᴛ == PKCS1WithSHA384 || ᴛ == PKCS1WithSHA512 || ᴛ == ECDSAWithP384AndSHA384 || ᴛ == ECDSAWithP521AndSHA512: {
            return true;
        }
        case var ᴛ when ᴛ == ECDSAWithP256AndSHA256: {
            // Before TLS 1.3, ECDSA algorithms are not constrained to a
            // curve, so this might be P-384 with SHA-256. The curve is
            // checked by authPolicyAllowsPublicKey.
            return version < VersionTLS13;
        }
        case var ᴛ when ᴛ == PKCS1WithSHA1 || ᴛ == ECDSAWithSHA1: {
            // SHA-1 is not the concern of this setting: it is left to the
            // tlssha1 GODEBUG setting, and the ECDSA curve is checked by
            // authPolicyAllowsPublicKey.
            return true;
        }}
        return false;
    }
    default: {
        throw panic("tls: internal error: unknown tlsauth policy");
        break;
    }}
}

// authPolicyAllowsPublicKey reports whether the tlsauth GODEBUG setting allows
// certificates with the public key pub.
internal static bool authPolicyAllowsPublicKey(cryptoꓸPublicKey pub) {
    var authPolicyᴛ1 = authPolicy;
    switch (ᐧ) {
    case {} when authPolicyᴛ1 == "all"u8: {
        return true;
    }
    case {} when authPolicyᴛ1 == "no256ecc"u8: {
        switch (pub.type()) {
        case ж<rsa.PublicKey> pubΔ2: {
            return true;
        }
        case ж<ecdsa.PublicKey> pubΔ2: {
            var evalᴛ1 = elliptic.P384();
            return AreEqual(pubΔ2.Curve, evalᴛ1) || ((elliptic.P521()) is var evalᴛ2 && AreEqual(pubΔ2.Curve, evalᴛ2));
        }}
        return false;
    }
    default: {
        throw panic("tls: internal error: unknown tlsauth policy");
        break;
    }}
}

// policyError is the error for something rejected by the tlskex or tlsauth
// GODEBUG setting.
partial struct policyError {
    internal @string setting; // "tlskex" or "tlsauth"
    internal @string value;
    internal @string msg; // what was rejected, such as "tls: certificate"
    internal bool tls13;  // whether it was rejected because value requires TLS 1.3
}

internal static @string Error⁔(/*this*/ ref policyError e) {
    if (e.tls13) {
        return fmt.Sprintf("%s (GODEBUG setting %s=%s requires TLS 1.3)"u8, e.msg, e.setting, e.value);
    }
    return fmt.Sprintf("%s is not allowed by GODEBUG setting %s=%s"u8, e.msg, e.setting, e.value);
}

// authPolicyAllowedChains returns the chains in which every certificate has a
// public key allowed by the tlsauth GODEBUG setting. If this results in no
// chains it returns an error.
internal static (slice<slice<ж<Δx509.Certificate>>>, error) authPolicyAllowedChains(slice<slice<ж<Δx509.Certificate>>> chains) {
    if (authPolicy == "all"u8) {
        return (chains, default);
    }

    var permittedChains = new slice<slice<ж<Δx509.Certificate>>>(0, len(chains));
chains:
    foreach (var (_, chain) in range(chains)) {
        foreach (var (_, cert) in range(chain)) {
            if (!authPolicyAllowsPublicKey(cert.PublicKey)) {
                goto continue_chains;
            }
        }
        permittedChains = append(permittedChains, chain);
continue_chains:;
    }
break_chains:;

    if (len(permittedChains) == 0) {
        return (default, new policyErrorжerror(Ꮡ(new policyError(setting: "tlsauth", value: authPolicy, msg: "tls: certificate chain"))));
    }

    return (permittedChains, default);
}

// kexPolicyAllowsSession reports whether the tlskex GODEBUG setting allows
// resuming a session of the given version that was established with the
// key exchange curveID.
//
// Up to TLS 1.2, resumption reuses the master secret of the original
// connection, so the original key exchange must be allowed. A zero curveID
// is the RSA key exchange, which is allowed.
//
// In TLS 1.3, resumption runs a new key exchange, subject to tlskex, so
// sessions are always resumed. Two things still rest on the original key
// exchange, through the PSK:
//
//   - Early data. It is protected only by the original key exchange, not
//     the fresh key exchange subject to tlskex. We accept this.
//
//   - Authentication. The PSK replaces the certificate, and tickets from
//     resumed connections extend the session indefinitely, so breaking the
//     original key exchange allows impersonating the peer. We accept this.
//
// TODO(filippo, nealpatel): Determine what the acceptable tradeoff is here.
internal static bool kexPolicyAllowsSession(uint16 version, CurveID curveID) {
    if (version >= VersionTLS13 || curveID == 0) {
        return true;
    }
    return kexPolicyAllowsCurve(curveID);
}

// authPolicySession returns a session with only the verified chains allowed by
// tlsauth, or nil if the session cannot be resumed. Filter before rechecking
// trust so that the chain that is still trusted must also satisfy tlsauth.
internal static ж<SessionState> authPolicySession(ж<SessionState> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    if (authPolicy == "all"u8 || len(s.peerCertificates) == 0) {
        return Ꮡs;
    }
    if (!authPolicyAllowsPublicKey(s.peerCertificates[0].PublicKey)) {
        return default;
    }
    if (len(s.verifiedChains) == 0) {
        return Ꮡs; // The certificate was not verified.
    }
    var (chains, err) = authPolicyAllowedChains(s.verifiedChains);
    if (err != nil) {
        return default;
    }
    if (len(chains) == len(s.verifiedChains)) {
        return Ꮡs;
    }
    // The cache or UnwrapSession may share this state across connections.
    ref var filtered = ref heap<SessionState>(s, out var Ꮡfiltered);
    filtered.verifiedChains = chains;
    return Ꮡfiltered;
}

} // end tls_package
