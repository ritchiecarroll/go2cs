namespace go.PromotedMethodNamedLikeStruct;

using fmt = fmt_package;
using embedded = go.PromotedMethodNamedLikeStruct.embedded_package;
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

public static slice<bool> Checks() {
    var (_, a) = ((any)new span())._<embedded.Span>(ᐧ);
    var (_, b) = ((any)(Ꮡ(new span())))._<embedded.Span>(ᐧ);
    var (_, c) = ((any)new tracer())._<embedded.Tracer>(ᐧ);
    var (_, d) = ((any)new tracerProvider())._<embedded.TracerProvider>(ᐧ);
    var (_, e) = ((any)(Ꮡ(new tracerProvider())))._<embedded.TracerProvider>(ᐧ);
    var (_, f) = ((any)new providerCore())._<embedded.TracerProvider>(ᐧ);
    var (_, g) = ((any)new providerCore())._<embedded.Tracer>(ᐧ);
    return [a, b, c, d, e, f, g];
}

partial struct namedField {
    /*embed*/ public go.PromotedMethodNamedLikeStruct.noop_package.TracerProvider TracerProvider;
}

partial struct byOrdinary {
    /*embed*/ internal namedField namedField;
    public nint TracerProvider;
}

// Go method set entry for the promoted 'namedField.TracerProvider.ΔTracerProvider.tracerProvider()' - selected through an interface embedded
// below a struct embed of byOrdinary; the struct or a shallower embed supplies its other methods.
internal static void tracerProvider⁔(/*this*/ byOrdinary recvᴛ) => recvᴛ.namedField.TracerProvider.ΔTracerProvider.tracerProvider();

partial struct byPointer {
    /*embed*/ internal ж<providerCore> providerCore;
    internal nint n;
}

partial struct TracerProvider {
    /*embed*/ internal providerCore providerCore;
    internal nint n;
}

// Go method set entry for the promoted 'providerCore.TracerProvider.ΔTracerProvider.tracerProvider()' - selected through an interface embedded
// below a struct embed of TracerProvider; the struct or a shallower embed supplies its other methods.
internal static void tracerProvider⁔(/*this*/ TracerProvider recvᴛ) => recvᴛ.providerCore.TracerProvider.ΔTracerProvider.tracerProvider();

partial interface reader {
    @string Read();
}

partial struct source {
    internal @string text;
}

partial struct inner {
    /*embed*/ internal reader reader;
}

partial struct reads {
    /*embed*/ internal inner inner;
}

partial struct mixed {
    /*embed*/ internal reads reads;
    internal nint reader;
}

// Go method set entry for the promoted 'reads.Read()' - selected through an interface embedded
// below a struct embed of mixed; the struct or a shallower embed supplies its other methods.
internal static @string Read⁔(/*this*/ mixed recvᴛ) => recvᴛ.reads.Read();

internal static @string Read⁔(/*this*/ source s) { return "read "u8 + s.text; }

internal partial interface Hidden_byValue /*dyn*/ {
    @string Read();
}

public static partial slice<@string> Hidden() {
    ref var m = ref heap<mixed>(new mixed(new reads(new inner(new source("a"))), 1), out var Ꮡm);
    Hidden_byValue byValue = m, byAddress = new mixedжHidden_byValue(Ꮡm);
    m.inner.reader = new source("b");
    var @out = slice<@string>([byValue.Read(), byAddress.Read(), m.Read()]);

    foreach (var (_, v) in range(slice<any>([new byOrdinary(), Ꮡ(new byOrdinary()), new byPointer(providerCore: Ꮡ(new providerCore())), Ꮡ(new byPointer(providerCore: Ꮡ(new providerCore()))), new TracerProvider(), Ꮡ(new TracerProvider())]))) {
        var (_, ok) = v._<embedded.TracerProvider>(ᐧ); if (ok) {
            @out = append(@out, (@string)"yes");
        } else {
            @out = append(@out, (@string)"no");
        }
    }

    embedded.TracerProvider a = new byOrdinary(TracerProvider: 2);
    embedded.TracerProvider b = new byPointerжTracerProvider(Ꮡ(new byPointer(providerCore: Ꮡ(new providerCore()))));
    embedded.TracerProvider c = new TracerProvider(n: 3);
    return append(@out, fmt.Sprint(a._<byOrdinary>().TracerProvider, b._<ж<byPointer>>().n, c._<TracerProvider>().n));
}

} // end sdk_package
