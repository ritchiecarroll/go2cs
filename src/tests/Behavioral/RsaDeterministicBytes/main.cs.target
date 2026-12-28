namespace go;

using Δcrypto = crypto_package;
using rsa = go.crypto.rsa_package;
using sha256 = go.crypto.sha256_package;
using fmt = fmt_package;
using big = math.big_package;
using go.crypto;
using math;
using Δio = io_package;

partial class main_package {

internal static ж<big.Int> prime(@string label, nint bits, int64 offset) {
    slice<byte> b = default;
    for (nint i = 0; len(b) * 8 < bits; i++) {
        var s = sha256.Sum256(slice<byte>(fmt.Sprintf("go2cs %s %d %d"u8, label, bits, i)));
        b = appendꓸꓸꓸ(b, s[..]);
    }
    b = b.slice(0, bits / 8);
    b[0] |= (byte)(0xc0);
    b[len(b) - 1] |= (byte)(1);
    var p = @new<big.Int>().SetBytes(b);
    return p.Add(p, big.NewInt(offset));
}

internal static ж<rsa.PrivateKey> key(nint bits, int64 pOffset, int64 qOffset) {
    var (p, q) = (prime("p", bits / 2, pOffset), prime("q", bits / 2, qOffset));
    var one = big.NewInt(1);
    var phi = @new<big.Int>().Mul(@new<big.Int>().Sub(p, one), @new<big.Int>().Sub(q, one));
    var k = Ꮡ(new rsa.PrivateKey(
        PublicKey: new rsa.PublicKey(N: @new<big.Int>().Mul(p, q), E: 65537),
        D: @new<big.Int>().ModInverse(big.NewInt(65537), phi),
        Primes: [p, q]
    ));
    k.Precompute();
    var err = k.Validate(); if (err != nil) {
        throw panic(err);
    }
    return k;
}

internal static void main() {
    foreach (var (_, k) in range(slice<ж<rsa.PrivateKey>>([key(1024, 766, 436), key(2048, 1132, 1570), key(3072, 178, 358), key(4096, 454, 712)]))) {
        nint size = k.N.BitLen();
        var n = sha256.Sum256(k.N.Bytes());
        fmt.Printf("%d modulus %x\n"u8, size, n[..8]);

        for (nint i = 0; i < 2; i++) {
            var h = sha256.Sum256(slice<byte>(fmt.Sprintf("message %d"u8, i)));
            var (sig, errΔ1) = rsa.SignPKCS1v15(default, k, Δcrypto.SHA256, h[..]);
            if (errΔ1 != nil) {
                throw panic(errΔ1);
            }
            var s = sha256.Sum256(sig);
            fmt.Printf("%d signature %d %x ... %x, sha256 %x\n"u8, size, i, sig[..8], sig.slice(len(sig) - 8), s[..8]);
            fmt.Println(size, "verify", rsa.VerifyPKCS1v15(k.ᏑPublicKey, Δcrypto.SHA256, h[..], sig));
            sig[len(sig) / 2] ^= (byte)(1);
            fmt.Println(size, "verify tampered", rsa.VerifyPKCS1v15(k.ᏑPublicKey, Δcrypto.SHA256, h[..], sig));
        }

        var em = new slice<byte>(k.of(rsa.PrivateKey.ᏑPublicKey).Size());
        em[1] = 2;
        @string text = "attack at dawn";
        for (nint i = 2; i < len(em) - len(text) - 1; i++) {
            em[i] = (byte)(i % 255 + 1);
        }
        copy(em.slice(len(em) - len(text)), text);
        var c = @new<big.Int>().Exp(@new<big.Int>().SetBytes(em), big.NewInt(65537), k.N);
        var (plain, err) = rsa.DecryptPKCS1v15(default, k, c.FillBytes(new slice<byte>(k.of(rsa.PrivateKey.ᏑPublicKey).Size())));
        fmt.Printf("%d decrypt %q %v\n"u8, size, plain, err);
    }
}

} // end main_package
