namespace go;

using fmt = fmt_package;
using embedded = PromotedMethodNamedLikeStruct.embedded_package;
using sdk = PromotedMethodNamedLikeStruct.sdk_package;
using trace = PromotedMethodNamedLikeStruct.trace_package;
using PromotedMethodNamedLikeStruct;

partial class main_package {

internal static partial void main() {
    trace.TracerProvider tp = sdk.NewTracerProvider("svc.");
    var t = tp.Tracer("api");
    var s = t.Start("op");
    fmt.Println(s.Name());

    any any1 = s;
    var (_, isSpan) = any1._<trace.Span>(ᐧ);
    fmt.Println(isSpan);

    switch (((any)tp).type()) {
    case {} ᴛ0 when ᴛ0._<embedded.Tracer>(out var _): {
        fmt.Println("a tracer");
        break;
    }
    case {} ᴛ0 when ᴛ0._<embedded.TracerProvider>(out var _): {
        fmt.Println("a provider");
        break;
    }}

    var (_, isTracer) = ((any)t)._<embedded.Tracer>(ᐧ);
    fmt.Println(isTracer, sdk.Checks());
    fmt.Println(sdk.Hidden());

    aliased();
}

} // end main_package
