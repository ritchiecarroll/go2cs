namespace go.PromotedMethodNamedLikeStruct;

using embedded = go.PromotedMethodNamedLikeStruct.embedded_package;
using go.PromotedMethodNamedLikeStruct;

partial class noop_package {

partial struct Span {
    /*embed*/ public go.PromotedMethodNamedLikeStruct.embedded_package.Span ΔSpan;
}

internal static @string Name⁔(/*this*/ Span _) { return "noop"; }

partial struct Tracer {
    /*embed*/ public go.PromotedMethodNamedLikeStruct.embedded_package.Tracer ΔTracer;
}

partial struct TracerProvider {
    /*embed*/ public go.PromotedMethodNamedLikeStruct.embedded_package.TracerProvider ΔTracerProvider;
}

} // end noop_package
