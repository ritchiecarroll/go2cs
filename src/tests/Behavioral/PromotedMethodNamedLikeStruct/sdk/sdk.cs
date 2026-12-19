namespace go.PromotedMethodNamedLikeStruct;

using noop = go.PromotedMethodNamedLikeStruct.noop_package;
using trace = go.PromotedMethodNamedLikeStruct.trace_package;
using go.PromotedMethodNamedLikeStruct;

partial class sdk_package {

partial struct span {
    /*embed*/ public go.PromotedMethodNamedLikeStruct.noop_package.Span Span;
    internal @string name;
}

internal static @string Name⁔(/*this*/ ref span s) { return s.name; }

partial struct tracer {
    /*embed*/ public go.PromotedMethodNamedLikeStruct.noop_package.Tracer Tracer;
    internal @string scope;
}

internal static trace.Span Start⁔(/*this*/ ref tracer t, @string name) { return new spanжSpan(Ꮡ(new span(name: t.scope + "/"u8 + name))); }

partial struct providerCore {
    /*embed*/ public go.PromotedMethodNamedLikeStruct.noop_package.TracerProvider TracerProvider;
}

partial struct tracerProvider {
    /*embed*/ internal providerCore providerCore;
    internal @string prefix;
}

internal static trace.Tracer Tracer⁔(/*this*/ ref tracerProvider p, @string name) { return new tracerжTracer(Ꮡ(new tracer(scope: p.prefix + name))); }

public static trace.TracerProvider NewTracerProvider(@string prefix) { return new tracerProviderжTracerProvider(Ꮡ(new tracerProvider(prefix: prefix))); }

} // end sdk_package
