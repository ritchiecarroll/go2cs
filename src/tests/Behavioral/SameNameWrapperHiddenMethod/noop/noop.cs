namespace go.SameNameWrapperHiddenMethod;

using embedded = go.SameNameWrapperHiddenMethod.embedded_package;
using go.SameNameWrapperHiddenMethod;

partial class noop_package {

partial struct Span {
    /*embed*/ public go.SameNameWrapperHiddenMethod.embedded_package.Span ΔSpan;
}

internal static @string Name⁔(/*this*/ Span _) { return "noop.Span"; }
internal static void End⁔(/*this*/ Span _) { }

} // end noop_package
