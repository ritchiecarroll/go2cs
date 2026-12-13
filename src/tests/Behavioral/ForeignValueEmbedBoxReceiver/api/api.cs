namespace go.ForeignValueEmbedBoxReceiver;

using bytes = bytes_package;
using meta = go.ForeignValueEmbedBoxReceiver.meta_package;
using go.ForeignValueEmbedBoxReceiver;

partial class api_package {

partial struct Pod {
    /*embed*/ public go.ForeignValueEmbedBoxReceiver.meta_package.TypeMeta TypeMeta;
    public @string Name;
}

partial struct Buf {
    /*embed*/ public bytes_package.Buffer Buffer;
}

partial struct Pair {
    public ж<meta.X> X;
    /*embed*/ public ж<go.ForeignValueEmbedBoxReceiver.meta_package.E> E;
}

partial struct Tagged {
    /*embed*/ public go.ForeignValueEmbedBoxReceiver.meta_package.Label Label;
    public nint N;
}

} // end api_package
