namespace go.DigitPathElement._9fans.net;

using httpsig = go.DigitPathElement._42wim.httpsig_package;
using go.DigitPathElement._42wim;

partial class acme_package {

partial struct Window {
    /*embed*/ public go.DigitPathElement._42wim.httpsig_package.Signer Signer;
    public @string Title;
}

partial struct Pair<K, V> {
    public K Key;
    public V Value;
}

public static ж<Window> Open(@string title) { return Ꮡ(new Window(httpsig.New((@string)"acme"), title)); }

internal static @string String⁔(/*this*/ ref Window w) { return "window "u8 + w.Title; }

} // end acme_package
