// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//go:build !fips140v1.0
namespace go.crypto.@internal.fips140test;

using mldsa = go.crypto.@internal.fips140.mldsa_package;
// import _ "embed" (init forced in ImportInitializers)
using fmt = fmt_package;
using go.crypto.@internal.fips140;

partial class fipstest_internal_test_package {

//go:embed acvp_capabilities_fips140v1.26.json
internal static slice<byte> capabilitiesJson = go.embed_package.ΔEmbedBytes<byte>(typeof(fipstest_internal_test_package).Assembly, "go.embed/crypto/internal/fips140test_test/", "acvp_capabilities_fips140v1.26.json");

internal static @string testConfigFile = "acvp_test_fips140v1.26.config.json";

[GoInit] internal static void init() {
    var evalᴛ1 = cmdMlDsaKeyGenAft(mldsa.NewPrivateKey44);
    commands["ML-DSA-44/keyGen"] = evalᴛ1;
    var evalᴛ2 = cmdMlDsaKeyGenAft(mldsa.NewPrivateKey65);
    commands["ML-DSA-65/keyGen"] = evalᴛ2;
    var evalᴛ3 = cmdMlDsaKeyGenAft(mldsa.NewPrivateKey87);
    commands["ML-DSA-87/keyGen"] = evalᴛ3;
    var evalᴛ4 = cmdMlDsaSigGenAft();
    commands["ML-DSA-44/sigGen"] = evalᴛ4;
    var evalᴛ5 = cmdMlDsaSigGenAft();
    commands["ML-DSA-65/sigGen"] = evalᴛ5;
    var evalᴛ6 = cmdMlDsaSigGenAft();
    commands["ML-DSA-87/sigGen"] = evalᴛ6;
    var evalᴛ7 = cmdMlDsaSigVerAft(mldsa.NewPublicKey44);
    commands["ML-DSA-44/sigVer"] = evalᴛ7;
    var evalᴛ8 = cmdMlDsaSigVerAft(mldsa.NewPublicKey65);
    commands["ML-DSA-65/sigVer"] = evalᴛ8;
    var evalᴛ9 = cmdMlDsaSigVerAft(mldsa.NewPublicKey87);
    commands["ML-DSA-87/sigVer"] = evalᴛ9;
}

internal static command cmdMlDsaKeyGenAft(Func<slice<byte>, (ж<mldsa.PrivateKey>, error)> keyGen) {
    return new command(
        requiredArgs: 1, // Seed
        handler: [GoFunc("cmdMlDsaKeyGenAft.func1")] (slice<slice<byte>> args) => {
            var seed = args[0];

            var (sk, err) = keyGen(seed);
            if (err != nil) {
                return (default, fmt.Errorf("generating ML-DSA 44 private key: %w"u8, err));
            }

            // Important: we must return the full encoding of sk, not the seed.
            return (slice<slice<byte>>([sk.PublicKey().Bytes(), mldsa.TestingOnlyPrivateKeySemiExpandedBytes(sk)]), default);
        }
    );
}

internal static command cmdMlDsaSigGenAft() {
    return new command(
        requiredArgs: 5, // secret key, message, randomizer, mu, context
        handler: [GoFunc("cmdMlDsaSigGenAft.func1")] (slice<slice<byte>> args) => {
            var skSmiExpanded = args[0];
            var message = args[1];              // Optional, exclusive with mu
            var randomizer = args[2];           // Optional
            @string context = (@string)args[3]; // Optional
            var mu = args[4];                   // Optional, exclusive with message

            var (sk, err) = mldsa.TestingOnlyNewPrivateKeyFromSemiExpanded(skSmiExpanded);
            if (err != nil) {
                return (default, fmt.Errorf("making ML-DSA private key from semi-expanded form: %w"u8, err));
            }

            var haveMessage = len(message) != 0;
            var haveRandomizer = len(randomizer) != 0;
            var haveMu = len(mu) != 0;

            slice<byte> sig = default;
            if (haveMessage && !haveRandomizer && !haveMu) {
                (sig, err) = mldsa.SignDeterministic(sk, message, context);
            } else if (haveMessage && haveRandomizer && !haveMu) {
                (sig, err) = mldsa.TestingOnlySignWithRandom(sk, message, context, randomizer);
            } else if (!haveMessage && !haveRandomizer && haveMu) {
                (sig, err) = mldsa.SignExternalMuDeterministic(sk, mu);
            } else if (!haveMessage && haveRandomizer && haveMu) {
                (sig, err) = mldsa.TestingOnlySignExternalMuWithRandom(sk, mu, randomizer);
            } else {
                return (default, fmt.Errorf(
                    "unsupported ML-DSA sigGen args: have message=%v have randomizer=%v haveMu=%v haveContext=%v"u8,
                    haveMessage, haveRandomizer, haveMu, len(context) != 0));
            }

            if (err != nil) {
                return (default, fmt.Errorf("creating deterministic ML-DSA signature: %w"u8, err));
            }

            return (slice<slice<byte>>([sig]), default);
        }
    );
}

internal static command cmdMlDsaSigVerAft(Func<slice<byte>, (ж<mldsa.PublicKey>, error)> pubKey) {
    return new command(
        requiredArgs: 5, // public key, message, signature, context, mu
        handler: [GoFunc("cmdMlDsaSigVerAft.func1")] (slice<slice<byte>> args) => {
            var pkRaw = args[0];
            var message = args[1]; // Optional, exclusive with mu
            var signature = args[2];
            @string context = (@string)args[3]; // Optional
            var mu = args[4];                   // Optional, exclusive with message

            var (pk, err) = pubKey(pkRaw);
            if (err != nil) {
                return (default, fmt.Errorf("loading ML-DSA public key: %w"u8, err));
            }

            var haveMessage = len(message) != 0;
            var haveMu = len(mu) != 0;
            if (haveMessage && !haveMu) {
                err = mldsa.Verify(pk, message, signature, context);
            } else if (!haveMessage && haveMu) {
                err = mldsa.VerifyExternalMu(pk, mu, signature);
            } else {
                return (default, fmt.Errorf(
                    "unsupported ML-DSA sigVer args: have message=%v haveMu=%v haveContext=%v"u8,
                    haveMessage, haveMu, len(context) != 0));
            }

            if (err != nil) {
                return (slice<slice<byte>>([[0]]), default);
            }

            return (slice<slice<byte>>([[1]]), default);
        }
    );
}

} // end fipstest_internal_test_package
