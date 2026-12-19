namespace go.PromotedMethodNamedLikeStruct;

using embedded = go.PromotedMethodNamedLikeStruct.embedded_package;
using go.PromotedMethodNamedLikeStruct;

partial class trace_package {

partial interface Span :
    embedded.Span
{
    @string Name();
}

partial interface Tracer :
    embedded.Tracer
{
    Span Start(@string name);
}

partial interface TracerProvider :
    embedded.TracerProvider
{
    Tracer Tracer(@string name);
}

} // end trace_package
