namespace go.github.com.golang_jwt.jwt.v5;

using crypto = crypto_package;
using rand = go.crypto.rand_package;
using rsa = go.crypto.rsa_package;
using go.crypto;
using hash = hash_package;
using io = io_package;

partial class jwt_package {

partial struct SigningMethodRSA {
    public @string Name;
    public crypto.Hash Hash;
}

public static ж<SigningMethodRSA> SigningMethodRS256;
public static ж<SigningMethodRSA> SigningMethodRS384;
public static ж<SigningMethodRSA> SigningMethodRS512;

internal static void initΔ4() {
    SigningMethodRS256 = Ꮡ(new SigningMethodRSA("RS256", crypto.SHA256));
    RegisterSigningMethod(SigningMethodRS256.Alg(), [GoFunc("init.4.func1")] () => new SigningMethodRSAжSigningMethod(SigningMethodRS256));

    SigningMethodRS384 = Ꮡ(new SigningMethodRSA("RS384", crypto.SHA384));
    RegisterSigningMethod(SigningMethodRS384.Alg(), [GoFunc("init.4.func2")] () => new SigningMethodRSAжSigningMethod(SigningMethodRS384));

    SigningMethodRS512 = Ꮡ(new SigningMethodRSA("RS512", crypto.SHA512));
    RegisterSigningMethod(SigningMethodRS512.Alg(), [GoFunc("init.4.func3")] () => new SigningMethodRSAжSigningMethod(SigningMethodRS512));
}

internal static @string Alg⁔(/*this*/ ref SigningMethodRSA m) {
    return m.Name;
}

internal static partial error Verify⁔(/*this*/ ref SigningMethodRSA m, @string signingString, slice<byte> sig, any key) {
    ж<rsa.PublicKey> rsaKey = default;
    bool ok = default;

    (rsaKey, ok) = key._<ж<rsa.PublicKey>>(ᐧ); if (!ok) {
        return newError("RSA verify expects *rsa.PublicKey", ErrInvalidKeyType);
    }

    if (!m.Hash.Available()) {
        return ErrHashUnavailable;
    }
    var hasher = m.Hash.New();
    hasher.Write(slice<byte>(signingString));

    var evalᴛ1 = hasher.Sum(default);
    return rsa.VerifyPKCS1v15(rsaKey, m.Hash, evalᴛ1, sig);
}

internal static partial (slice<byte>, error) Sign⁔(/*this*/ ref SigningMethodRSA m, @string signingString, any key) {
    ж<rsa.PrivateKey> rsaKey = default;
    bool ok = default;

    (rsaKey, ok) = key._<ж<rsa.PrivateKey>>(ᐧ); if (!ok) {
        return (default, newError("RSA sign expects *rsa.PrivateKey", ErrInvalidKeyType));
    }

    if (!m.Hash.Available()) {
        return (default, ErrHashUnavailable);
    }

    var hasher = m.Hash.New();
    hasher.Write(slice<byte>(signingString));

    var evalᴛ1 = hasher.Sum(default);
    var (sigBytes, err) = rsa.SignPKCS1v15(rand.Reader, rsaKey, m.Hash, evalᴛ1); if (err == nil) {
        return (sigBytes, default);
    } else {
        return (default, err);
    }
}

} // end jwt_package
