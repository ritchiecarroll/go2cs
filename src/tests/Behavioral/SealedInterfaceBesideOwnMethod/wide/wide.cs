namespace go.SealedInterfaceBesideOwnMethod;

using trace = go.SealedInterfaceBesideOwnMethod.trace_package;
using go.SealedInterfaceBesideOwnMethod;

partial class wide_package {

partial interface Counter :
    trace.Span
{
    nint Count();
}

partial interface Other :
    trace.Span
{
    void Other();
}

} // end wide_package
