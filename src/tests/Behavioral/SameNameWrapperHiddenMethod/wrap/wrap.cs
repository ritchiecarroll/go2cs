namespace go.SameNameWrapperHiddenMethod;

using trace = go.SameNameWrapperHiddenMethod.trace_package;
using go.SameNameWrapperHiddenMethod;

partial class wrap_package {

partial struct Span {
    /*embed*/ public go.SameNameWrapperHiddenMethod.trace_package.Span ΔSpan;
}

partial struct Deep {
    /*embed*/ public Span Span;
}

// Go method set entry for the promoted 'Span.End()' - selected through an interface embedded
// below a struct embed of Deep; the struct or a shallower embed supplies its other methods.
internal static void End⁔(/*this*/ Deep recvᴛ) => recvᴛ.Span.End();

// Go method set entry for the promoted 'Span.Name()' - selected through an interface embedded
// below a struct embed of Deep; the struct or a shallower embed supplies its other methods.
internal static @string Name⁔(/*this*/ Deep recvᴛ) => recvᴛ.Span.Name();

// Go method set entry for the promoted 'Span.ΔSpan.span()' - selected through an interface embedded
// below a struct embed of Deep; the struct or a shallower embed supplies its other methods.
internal static @string span⁔(/*this*/ Deep recvᴛ) => recvᴛ.Span.ΔSpan.span();

partial struct PointerDeep {
    /*embed*/ public ж<Span> Span;
}

// Go method set entry for the promoted 'Span.Value.End()' - selected through an interface embedded
// below a struct embed of PointerDeep; the struct or a shallower embed supplies its other methods.
internal static void End⁔(/*this*/ PointerDeep recvᴛ) => recvᴛ.Span.Value.End();

// Go method set entry for the promoted 'Span.Value.Name()' - selected through an interface embedded
// below a struct embed of PointerDeep; the struct or a shallower embed supplies its other methods.
internal static @string Name⁔(/*this*/ PointerDeep recvᴛ) => recvᴛ.Span.Value.Name();

// Go method set entry for the promoted 'Span.Value.ΔSpan.span()' - selected through an interface embedded
// below a struct embed of PointerDeep; the struct or a shallower embed supplies its other methods.
internal static @string span⁔(/*this*/ PointerDeep recvᴛ) => recvᴛ.Span.Value.ΔSpan.span();

partial struct Defined /*Deep*/;

// Go method set entry for 'Defined.End()', which Deep promotes from an embedded field; Defined is defined over it.
internal static void End⁔(/*this*/ Defined recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Defined, Deep>(ref recvᴛ).Span.ΔSpan.End();

// Go method set entry for 'Defined.Name()', which Deep promotes from an embedded field; Defined is defined over it.
internal static @string Name⁔(/*this*/ Defined recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Defined, Deep>(ref recvᴛ).Span.ΔSpan.Name();

// Go method set entry for 'Defined.span()', which Deep promotes from an embedded field; Defined is defined over it.
internal static @string span⁔(/*this*/ Defined recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Defined, Deep>(ref recvᴛ).Span.ΔSpan.span();

} // end wrap_package
