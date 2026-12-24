namespace go.DigitPathElement._42wim;

partial class httpsig_package {

partial interface Signer {
    @string Sign(@string text);
}

partial struct Algorithm /*@string*/;

partial struct signer {
    internal Algorithm algorithm;
}

internal static @string Sign⁔(/*this*/ ref signer s, @string text) { return ((@string)s.algorithm) + ":"u8 + text; }

public static Signer New(Algorithm algorithm) { return new signerжSigner(Ꮡ(new signer(algorithm))); }

} // end httpsig_package
