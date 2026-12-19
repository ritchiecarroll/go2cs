namespace go.EmbeddedFuncTypePromotion;

partial class fnlib_package {

public delegate nint Handler(nint x);

internal static partial nint Serve⁔(/*this*/ Handler h, nint x) { return h(x) * 10; }

internal static partial nint Twice⁔(/*this*/ Handler h, nint x) { return h(h(x)); }

partial interface Server {
    nint Serve(nint x);
}

} // end fnlib_package
