namespace go.ForeignSameNameValueEmbedIface;

using bytes = bytes_package;
using innerlib = go.ForeignSameNameValueEmbedIface.innerlib_package;
using go.ForeignSameNameValueEmbedIface;

partial class nflib_package {

partial struct Buffer {
    public bytes.Buffer ΔBuffer;
    /*embed*/ public go.ForeignSameNameValueEmbedIface.innerlib_package.Inner Inner;
}

internal static (nint, nint) Counts⁔(/*this*/ ref Buffer b) { return (b.Inner.N(), b.ΔBuffer.Len()); }

partial struct Outer {
    public bytes.Buffer Buffer;
    /*embed*/ public go.ForeignSameNameValueEmbedIface.innerlib_package.Inner Inner;
}

internal static (nint, nint) Counts⁔(/*this*/ ref Outer o) { return (o.Inner.N(), o.Buffer.Len()); }

} // end nflib_package
