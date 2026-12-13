namespace go.widgets.org;

using ꓸꓸꓸWidget = variadic<widgets_package.Widget>;

partial class widgets_package {

partial struct Widget {
    public nint N;
}

internal static nint Double⁔(/*this*/ Widget w) { return w.N * 2; }

public static nint Count(params ꓸꓸꓸWidget wsʗp) {
    var ws = wsʗp.sslice();

    return len(ws);
}

} // end widgets_package
