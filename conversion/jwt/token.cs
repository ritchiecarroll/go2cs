global using VerificationKey = object;

namespace go.github.com.golang_jwt.jwt.v5;

using crypto = crypto_package;
using base64 = encoding.base64_package;
using json = encoding.json_package;
using encoding;
using ꓸꓸꓸTokenOption = variadic<jwt_package.TokenOption>;

partial class jwt_package {

public delegate (any, error) Keyfunc(ж<Token> _);

partial interface VerificationKeyᴛ1<ΔT> /*dyn*/ {
    //  Type constraints: crypto.PublicKey | []uint8
    // Derived operators: none
}

partial struct VerificationKeySet {
    public slice<VerificationKey> Keys;
}

partial struct Token {
    public @string Raw;
    public SigningMethod Method;
    public map<@string, any> Header;
    public Claims Claims;
    public slice<byte> Signature;
    public bool Valid;
}

public static partial ж<Token> New(SigningMethod method, params ꓸꓸꓸTokenOption optsʗp) {
    var opts = optsʗp;

    return NewWithClaims(method, new MapClaims(new map<@string, any>{}), opts.ꓸꓸꓸ);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object jwtˢ = (@string)"JWT"u8;

public static partial ж<Token> NewWithClaims(SigningMethod method, Claims claims, params ꓸꓸꓸTokenOption optsʗp) {
    var opts = optsʗp.sslice();

    return Ꮡ(new Token(
        Header: new map<@string, any>{
            ["typ"] = jwtˢ,
            ["alg"] = method.Alg()
        },
        Claims: claims,
        Method: method
    ));
}

internal static partial (@string, error) SignedString⁔(/*this*/ ref Token t, any key) {
    var (sstr, err) = t.SigningString();
    if (err != nil) {
        return ("", err);
    }

    (var sig, err) = t.Method.Sign(sstr, key);
    if (err != nil) {
        return ("", err);
    }

    t.Signature = sig;

    return (sstr + "." + t.EncodeSegment(sig), default);
}

internal static (@string, error) SigningString⁔(/*this*/ ref Token t) {
    var (h, err) = json.Marshal(t.Header);
    if (err != nil) {
        return ("", err);
    }

    (var c, err) = json.Marshal(t.Claims);
    if (err != nil) {
        return ("", err);
    }

    return (t.EncodeSegment(h) + "." + t.EncodeSegment(c), default);
}

internal static @string EncodeSegment⁔(/*this*/ ref Token _, slice<byte> seg) {
    return base64.RawURLEncoding.EncodeToString(seg);
}

} // end jwt_package
