namespace go;

using fmt = fmt_package;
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
}

} // end main_package
