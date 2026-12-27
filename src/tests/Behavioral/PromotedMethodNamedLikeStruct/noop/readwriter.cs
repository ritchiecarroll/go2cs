namespace go.PromotedMethodNamedLikeStruct;

using io = io_package;

partial class noop_package {

partial struct ReadWriter {
    /*embed*/ public io_package.ReadWriter ΔReadWriter;
}
partial struct Other {
    /*embed*/ public io_package.ReadWriter ReadWriter;
}

} // end noop_package
