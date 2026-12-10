namespace go.ForeignSameNameValueEmbedIface;

using bytes = bytes_package;

partial class snvlib_package {

partial struct Buffer {
    /*embed*/ public bytes_package.Buffer ΔBuffer;
    public array<byte> Tmp = new(64);
}

partial struct Buf {
    /*embed*/ public bytes_package.Buffer Buffer;
}

} // end snvlib_package
