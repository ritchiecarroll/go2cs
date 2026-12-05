namespace go.PointerEmbedQualified;

using io = io_package;
using fs = go.io.fs_package;
using go.io;

partial class wrap_package {

partial struct Wrapped {
    /*embed*/ public ж<go.io.fs_package.PathError> PathError;
    public nint N;
}

public static Wrapped New(@string op) {
    return new Wrapped(Ꮡ(new fs.PathError(Op: op, Path: "wrap", Err: io.EOF)), 2);
}

} // end wrap_package
